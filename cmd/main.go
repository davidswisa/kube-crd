package main

import (
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"

	demov1alpha1 "example.com/hello-crd/api/v1alpha1"
	"example.com/hello-crd/internal/controller"
)

var (
	scheme   = runtime.NewScheme()
	setupLog = ctrl.Log.WithName("setup")
)

func init() {
	// Register standard Kubernetes built-in resources (Pod, Deployment, ConfigMap, etc.)
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))

	// Register our custom HelloApp CRD types!
	utilruntime.Must(demov1alpha1.AddToScheme(scheme))
}

func main() {
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))

	// 1. Create the Controller Manager (connects to cluster using ~/.kube/config or in-cluster config)
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
	})
	if err != nil {
		setupLog.Error(err, "unable to start manager")
		os.Exit(1)
	}

	// 2. Register our HelloAppReconciler with the Manager
	if err = (&controller.HelloAppReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}).SetupWithManager(mgr); err != nil {
		setupLog.Error(err, "unable to create controller", "controller", "HelloApp")
		os.Exit(1)
	}

	// 3. Start watching resources until SIGINT / SIGTERM
	setupLog.Info("starting manager")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		setupLog.Error(err, "problem running manager")
		os.Exit(1)
	}
}
