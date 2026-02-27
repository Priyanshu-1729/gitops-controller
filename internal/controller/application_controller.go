package controller

import (
	"context"
	"os"
	"path/filepath"
	"time"

	gitopsv1 "github.com/Priyanshu-1729/kube-ci-cd-controller/api/v1"
	"github.com/go-logr/logr"
	git "github.com/go-git/go-git/v5"

	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/serializer/yaml"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type ApplicationReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}



func (r *ApplicationReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {

	r.Log.Info("Reconciling Application",
		"name", req.Name,
		"namespace", req.Namespace,
	)

	app := &gitopsv1.Application{}
	if err := r.Get(ctx, req.NamespacedName, app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Always attempt sync
	if err := r.syncApplication(ctx, app); err != nil {
		r.Log.Error(err, "Sync failed")
		app.Status.SyncStatus = "Failed"
		_ = r.Status().Update(ctx, app)
		return ctrl.Result{RequeueAfter: 10 * time.Second}, nil
	}

	app.Status.SyncStatus = "Synced"
	_ = r.Status().Update(ctx, app)

	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *ApplicationReconciler) syncApplication(
	ctx context.Context,
	app *gitopsv1.Application,
) error {

	r.Log.Info("Cloning repository", "repo", app.Spec.RepoURL)

	tmpDir := filepath.Join(os.TempDir(), app.Name)

	_ = os.RemoveAll(tmpDir)

	_, err := git.PlainClone(tmpDir, false, &git.CloneOptions{
		URL:      app.Spec.RepoURL,
		Progress: os.Stdout,
	})
	if err != nil {
		return err
	}

	r.Log.Info("Repository cloned", "path", tmpDir)

	manifestPath := filepath.Join(tmpDir, app.Spec.Path)

	return r.applyManifests(ctx, manifestPath, app.Spec.TargetNamespace)
}

func (r *ApplicationReconciler) applyManifests(
	ctx context.Context,
	manifestPath string,
	targetNamespace string,
) error {

	decoder := yaml.NewDecodingSerializer(unstructured.UnstructuredJSONScheme)

	err := filepath.Walk(manifestPath, func(path string, info os.FileInfo, err error) error {

		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".yaml" && filepath.Ext(path) != ".yml" {
			return nil
		}

		r.Log.Info("Applying manifest", "file", path)

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		obj := &unstructured.Unstructured{}
		_, _, err = decoder.Decode(data, nil, obj)
		if err != nil {
			return err
		}

		if obj.GetNamespace() == "" {
			obj.SetNamespace(targetNamespace)
		}

		key := client.ObjectKey{
			Name:      obj.GetName(),
			Namespace: obj.GetNamespace(),
		}

		existing := &unstructured.Unstructured{}
		existing.SetGroupVersionKind(obj.GroupVersionKind())

		err = r.Get(ctx, key, existing)
		if err != nil {
			// Create if not exists
			return r.Create(ctx, obj)
		}

		// Update if exists
		obj.SetResourceVersion(existing.GetResourceVersion())
		return r.Update(ctx, obj)
	})

	return err
}

func (r *ApplicationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gitopsv1.Application{}).
		Complete(r)
}