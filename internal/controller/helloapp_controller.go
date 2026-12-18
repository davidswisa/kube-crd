package controller

import (
	"context"
	"strings"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
)

// HelloAppReconciler reconciles a HelloApp object.
type HelloAppReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *HelloAppReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// 1. Fetch the HelloApp instance from the Kubernetes API / local cache.
	var helloApp demov1alpha1.HelloApp
	if err := r.Get(ctx, req.NamespacedName, &helloApp); err != nil {
		// If the object was deleted, ignore the not-found error and stop reconciling.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 2. Compute the desired outcome from Spec.
	count := int(helloApp.Spec.Count)
	if count <= 0 {
		count = 1
	}
	parts := make([]string, count)
	for i := 0; i < count; i++ {
		parts[i] = helloApp.Spec.Message
	}
	desiredGreeting := strings.Join(parts, " | ")

	logger.Info("Reconciling HelloApp",
		"name", helloApp.Name,
		"message", helloApp.Spec.Message,
		"count", count,
	)

	// 3. Compare current Status with desired Status (idempotency check!).
	if helloApp.Status.RenderedGreeting == desiredGreeting && helloApp.Status.Ready {
		return ctrl.Result{}, nil
	}

	// 4. Update only the Status subresource in Kubernetes.
	helloApp.Status.RenderedGreeting = desiredGreeting
	helloApp.Status.Ready = true
	if err := r.Status().Update(ctx, &helloApp); err != nil {
		logger.Error(err, "Failed to update HelloApp status")
		return ctrl.Result{}, err
	}

	logger.Info("Successfully updated HelloApp status", "renderedGreeting", desiredGreeting)
	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager so it watches HelloApp resources.
func (r *HelloAppReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&demov1alpha1.HelloApp{}).
		Complete(r)
}
