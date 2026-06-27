/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	schedulerv1alpha1 "github.com/soolame/placr/api/v1alpha1"
)

// PlacementPolicyReconciler reconciles a PlacementPolicy object
type PlacementPolicyReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=scheduler.io,resources=placementpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=scheduler.io,resources=placementpolicies/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=scheduler.io,resources=placementstates,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=scheduler.io,resources=placementstates/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch

// Reconcile calculates current allocation and writes the next optimal capacity assignment to PlacementState.
func (r *PlacementPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the PlacementPolicy
	policy := &schedulerv1alpha1.PlacementPolicy{}
	err := r.Get(ctx, req.NamespacedName, policy)
	if err != nil {
		if errors.IsNotFound(err) {
			logger.Info("PlacementPolicy resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		logger.Error(err, "Failed to get PlacementPolicy")
		return ctrl.Result{}, err
	}

	// 2. Ensure corresponding PlacementState exists
	state := &schedulerv1alpha1.PlacementState{}
	err = r.Get(ctx, types.NamespacedName{Namespace: policy.Namespace, Name: policy.Name}, state)
	if err != nil {
		if errors.IsNotFound(err) {
			// Create PlacementState if it doesn't exist
			logger.Info("Creating a new PlacementState", "Namespace", policy.Namespace, "Name", policy.Name)
			state = &schedulerv1alpha1.PlacementState{
				ObjectMeta: metav1.ObjectMeta{
					Name:      policy.Name,
					Namespace: policy.Namespace,
				},
				Spec: schedulerv1alpha1.PlacementStateSpec{
					PolicyName: policy.Name,
				},
			}
			if err := r.Create(ctx, state); err != nil {
				logger.Error(err, "Failed to create PlacementState")
				return ctrl.Result{}, err
			}
		} else {
			logger.Error(err, "Failed to get PlacementState")
			return ctrl.Result{}, err
		}
	}

	// 3. Fetch all active Pods matching policy's Selector
	selector, err := metav1.LabelSelectorAsSelector(&policy.Spec.Selector)
	if err != nil {
		logger.Error(err, "Invalid label selector on policy")
		return ctrl.Result{}, err
	}

	podList := &corev1.PodList{}
	err = r.List(ctx, podList, client.InNamespace(policy.Namespace), client.MatchingLabelsSelector{Selector: selector})
	if err != nil {
		logger.Error(err, "Failed to list matching Pods")
		return ctrl.Result{}, err
	}

	// 4. Count active Pods matching our assigned capacity labels
	var spotCount, onDemandCount int32
	for _, pod := range podList.Items {
		// Ignore dead or completed Pods
		if pod.Status.Phase == corev1.PodSucceeded || pod.Status.Phase == corev1.PodFailed {
			continue
		}
		// Also ignore Pods that are currently being deleted
		if pod.DeletionTimestamp != nil {
			continue
		}

		capType, assigned := pod.Labels["scheduler.io/assigned-capacity"]
		if assigned {
			if capType == "spot" {
				spotCount++
			} else if capType == "on-demand" {
				onDemandCount++
			}
		}
	}

	totalCount := spotCount + onDemandCount

	// 5. Calculate next assignment
	nextAssignment := "spot" // Default fallback

	if totalCount == 0 {
		// If starting from zero, check if we want Spot capacity first
		if policy.Spec.Distribution.Spot > 0 {
			nextAssignment = "spot"
		} else {
			nextAssignment = "on-demand"
		}
	} else {
		// Determine target spot ratio for the (T+1)-th pod
		nextTotal := totalCount + 1
		targetSpotCount := float64(nextTotal) * float64(policy.Spec.Distribution.Spot) / 100.0

		// If current spot count is less than the target spot count, assign Spot next
		if float64(spotCount) < targetSpotCount {
			nextAssignment = "spot"
		} else {
			nextAssignment = "on-demand"
		}
	}

	// 6. Update PlacementState Status
	state.Status.Total = totalCount
	state.Status.Spot = spotCount
	state.Status.OnDemand = onDemandCount
	state.Status.NextAssignment = nextAssignment

	if err := r.Status().Update(ctx, state); err != nil {
		logger.Error(err, "Failed to update PlacementState Status")
		return ctrl.Result{}, err
	}

	// 7. Update PlacementPolicy Status (to expose metrics)
	policy.Status.ActivePods = totalCount
	if err := r.Status().Update(ctx, policy); err != nil {
		logger.Error(err, "Failed to update PlacementPolicy Status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully reconciled metrics",
		"policy", policy.Name,
		"totalActive", totalCount,
		"spot", spotCount,
		"onDemand", onDemandCount,
		"nextOptimalAssignment", nextAssignment,
	)

	return ctrl.Result{}, nil
}

// mapPodToPolicies maps any Pod event to the corresponding PlacementPolicy Reconcile requests.
func (r *PlacementPolicyReconciler) mapPodToPolicies(ctx context.Context, obj client.Object) []reconcile.Request {
	pod, ok := obj.(*corev1.Pod)
	if !ok {
		return nil
	}

	// List all policies in the same namespace
	policies := &schedulerv1alpha1.PlacementPolicyList{}
	if err := r.List(ctx, policies, client.InNamespace(pod.Namespace)); err != nil {
		return nil
	}

	var requests []reconcile.Request
	for _, policy := range policies.Items {
		selector, err := metav1.LabelSelectorAsSelector(&policy.Spec.Selector)
		if err != nil {
			continue
		}
		if selector.Matches(labels.Set(pod.Labels)) {
			requests = append(requests, reconcile.Request{
				NamespacedName: types.NamespacedName{
					Namespace: policy.Namespace,
					Name:      policy.Name,
				},
			})
		}
	}
	return requests
}

// SetupWithManager sets up the controller with the Manager.
func (r *PlacementPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&schedulerv1alpha1.PlacementPolicy{}).
		// Watch Pod events and map them to their matching PlacementPolicy
		Watches(
			&corev1.Pod{},
			handler.EnqueueRequestsFromMapFunc(r.mapPodToPolicies),
		).
		Complete(r)
}
