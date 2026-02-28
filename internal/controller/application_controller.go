package controller

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	gitopsv1 "github.com/Priyanshu-1729/kube-ci-cd-controller/api/v1"
	"github.com/go-logr/logr"
	git "github.com/go-git/go-git/v5"
	
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/runtime/serializer/yaml"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"time"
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

	if err := r.syncApplication(ctx, app); err != nil {
		r.Log.Error(err, "Sync failed")
		app.Status.SyncStatus = "Failed"
		_ = r.Status().Update(ctx, app)
		return ctrl.Result{}, err
	}

	app.Status.SyncStatus = "Synced"
	_ = r.Status().Update(ctx, app)

	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

func (r *ApplicationReconciler) syncApplication(
	ctx context.Context,
	app *gitopsv1.Application,
) error {

	tmpDir := filepath.Join(os.TempDir(), app.Name)
	_ = os.RemoveAll(tmpDir)

	r.Log.Info("Cloning repository", "repo", app.Spec.RepoURL)

	repo, err := git.PlainClone(tmpDir, false, &git.CloneOptions{
		URL: app.Spec.RepoURL,
	})
	if err != nil {
		return err
	}

	ref, err := repo.Head()
	if err != nil {
		return err
	}

	commitHash := ref.Hash().String()

	if app.Status.LastCommit == commitHash {
		r.Log.Info("No new commit detected. Checking for drift.")
		
		manifestPath := filepath.Join(tmpDir, app.Spec.Path)

		desired, err := r.applyManifests(ctx, app, manifestPath, app.Spec.TargetNamespace)
		if err != nil {
			return err
		}

		return r.pruneResources(ctx, app, app.Spec.TargetNamespace, desired)
	}

	r.Log.Info("New commit detected", "commit", commitHash)

	manifestPath := filepath.Join(tmpDir, app.Spec.Path)

	desired, err := r.applyManifests(ctx, app, manifestPath, app.Spec.TargetNamespace)
	if err != nil {
		return err
	}

	if err := r.pruneResources(ctx, app, app.Spec.TargetNamespace, desired); err != nil {
		return err
	}

	app.Status.LastCommit = commitHash
	return nil
}

func (r *ApplicationReconciler) applyManifests(
	ctx context.Context,
	app *gitopsv1.Application,
	manifestPath string,
	targetNamespace string,
) (map[string]schema.GroupVersionKind, error) {

	decoder := yaml.NewDecodingSerializer(unstructured.UnstructuredJSONScheme)
	desiredResources := make(map[string]schema.GroupVersionKind)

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

		// Add ownership label
		labels := obj.GetLabels()
		if labels == nil {
			labels = map[string]string{}
		}
		labels["gitops.myorg/application"] = app.Name
		obj.SetLabels(labels)

		key := client.ObjectKey{
			Name:      obj.GetName(),
			Namespace: obj.GetNamespace(),
		}

		existing := &unstructured.Unstructured{}
		existing.SetGroupVersionKind(obj.GroupVersionKind())

		err = r.Get(ctx, key, existing)
		if err != nil {
			if err := r.Create(ctx, obj); err != nil {
				return err
			}
		} else {
			obj.SetResourceVersion(existing.GetResourceVersion())
			if err := r.Update(ctx, obj); err != nil {
				return err
			}
		}

		resourceKey := fmt.Sprintf("%s/%s", obj.GetKind(), obj.GetName())
		desiredResources[resourceKey] = obj.GroupVersionKind()

		return nil
	})

	return desiredResources, err
}

func (r *ApplicationReconciler) pruneResources(
	ctx context.Context,
	app *gitopsv1.Application,
	namespace string,
	desired map[string]schema.GroupVersionKind,
) error {

	// Collect unique GVKs
	uniqueGVKs := make(map[schema.GroupVersionKind]bool)
	for _, gvk := range desired {
		uniqueGVKs[gvk] = true
	}

	for gvk := range uniqueGVKs {

		list := &unstructured.UnstructuredList{}
		list.SetGroupVersionKind(schema.GroupVersionKind{
			Group:   gvk.Group,
			Version: gvk.Version,
			Kind:    gvk.Kind + "List",
		})

		err := r.List(ctx, list,
			client.InNamespace(namespace),
			client.MatchingLabels{
				"gitops.myorg/application": app.Name,
			},
		)
		if err != nil {
			return err
		}

		for _, item := range list.Items {
			key := fmt.Sprintf("%s/%s", item.GetKind(), item.GetName())
			if _, exists := desired[key]; !exists {
				r.Log.Info("Pruning resource", "name", item.GetName())
				if err := r.Delete(ctx, &item); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

func (r *ApplicationReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&gitopsv1.Application{}).
		Complete(r)
}