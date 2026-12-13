// Package application reconciles Applications: it writes the resources of
// their components with server-side apply, owned by the Application
// (ADR-0007).
package application

import (
	"context"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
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
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;patch

// Reconcile applies the resources of each component of the Application.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var app v1alpha1.Application
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	for _, c := range app.Spec.Components {
		if err := r.reconcileComponent(ctx, &app, c); err != nil {
			return ctrl.Result{}, err
		}
	}
	return ctrl.Result{}, nil
}

// reconcileComponent applies the Deployment of a component, and its Service
// when it has ports.
func (r *Reconciler) reconcileComponent(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component) error {
	deployment := stateless.Deployment(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
	if err := r.apply(ctx, "Deployment", app.Namespace, c.Name, deployment); err != nil {
		return err
	}
	service := stateless.Service(app.Name, app.Namespace, c)
	if service == nil {
		return nil
	}
	return r.apply(ctx, "Service", app.Namespace, c.Name, service.WithOwnerReferences(ownerReference(app)))
}

// apply applies a resource of a component with server-side apply, as
// Katamaran, taking over the fields others changed.
func (r *Reconciler) apply(ctx context.Context, kind, namespace, name string, resource runtime.ApplyConfiguration) error {
	if err := r.Apply(ctx, resource, client.FieldOwner(v1alpha1.Manager), client.ForceOwnership); err != nil {
		return fmt.Errorf("failed to apply the %s of component %q: %w", kind, name, err)
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Applied "+kind, kind, klog.KRef(namespace, name))
	return nil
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
// and the Deployments and Services they own.
func (r *Reconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		Named("application").
		For(&v1alpha1.Application{}).
		Owns(&apps.Deployment{}).
		Owns(&core.Service{}).
		Complete(r)
}
