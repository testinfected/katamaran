// Package application reconciles Applications: it writes the resources of
// their components with server-side apply, owned by the Application
// (ADR-0007).
package application

import (
	"context"
	"fmt"

	apps "k8s.io/api/apps/v1"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/katamaran/api/v1alpha1"
	"github.com/testinfected/katamaran/internal/component/stateless"
)

// Reconciler reconciles Applications.
type Reconciler struct {
	client.Client
}

// +kubebuilder:rbac:groups=katamaran.io,resources=applications,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;patch

// Reconcile applies the Deployment of each component of the Application.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := ctrl.LoggerFrom(ctx)

	var app v1alpha1.Application
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	for _, c := range app.Spec.Components {
		deployment := stateless.Deployment(app.Name, app.Namespace, c).
			WithOwnerReferences(ownerReference(&app))
		if err := r.Apply(ctx, deployment, client.FieldOwner(v1alpha1.Manager), client.ForceOwnership); err != nil {
			return ctrl.Result{}, fmt.Errorf("failed to apply the Deployment of component %q: %w", c.Name, err)
		}
		log.V(1).Info("Applied Deployment", "Deployment", klog.KRef(app.Namespace, c.Name))
	}
	return ctrl.Result{}, nil
}

// ownerReference makes app the controller of a resource, so the resource is
// deleted with it and reconciles it when it changes.
func ownerReference(app *v1alpha1.Application) *meta.OwnerReferenceApplyConfiguration {
	return meta.OwnerReference().
		WithAPIVersion(v1alpha1.GroupVersion.String()).
		WithKind("Application").
		WithName(app.Name).
		WithUID(app.UID).
		WithController(true).
		WithBlockOwnerDeletion(true)
}

// SetupWithManager registers the reconciler with mgr, watching Applications
// and the Deployments they own.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("application").
		For(&v1alpha1.Application{}).
		Owns(&apps.Deployment{}).
		Complete(r)
}
