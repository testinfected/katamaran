// Package application reconciles Applications: it writes the resources of
// their components with server-side apply, owned by the Application
// (ADR-0007).
package application

import (
	"context"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/client-go/tools/events"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/katamaran/api/v1alpha1"
	"github.com/testinfected/katamaran/internal/component/stateless"
)

// Reconciler reconciles Applications.
type Reconciler struct {
	client.Client
	// Recorder records the events of Applications.
	Recorder events.EventRecorder
}

// NewReconciler returns a reconciler that reads and writes through mgr, and
// records events as the application controller.
func NewReconciler(mgr ctrl.Manager) *Reconciler {
	return &Reconciler{
		Client:   mgr.GetClient(),
		Recorder: mgr.GetEventRecorder(v1alpha1.Group + "/application"),
	}
}

// +kubebuilder:rbac:groups=katamaran.io,resources=applications,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;patch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;patch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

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
	if err := r.apply(ctx, app, &apps.Deployment{Name: c.Name, Namespace: app.Namespace}, deployment); err != nil {
		return err
	}
	if !stateless.Exposed(c) {
		return nil
	}
	service := stateless.Service(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
	return r.apply(ctx, app, &core.Service{Name: c.Name, Namespace: app.Namespace}, service)
}

// apply applies a resource of a component with server-side apply, as
// Katamaran, taking over the fields others changed. A resource of that name
// the Application doesn't control is left alone.
func (r *Reconciler) apply(ctx context.Context, app *v1alpha1.Application, existing client.Object, resource runtime.ApplyConfiguration) error {
	kind := kindOf(existing)
	foreign, err := r.isForeign(ctx, app, existing)
	if err != nil {
		return fmt.Errorf("failed to read the %s of component %q: %w", kind, existing.GetName(), err)
	}
	if foreign {
		r.leaveAlone(ctx, app, kind, existing)
		return nil
	}
	if err := r.Apply(ctx, resource, client.FieldOwner(v1alpha1.Manager), client.ForceOwnership); err != nil {
		return fmt.Errorf("failed to apply the %s of component %q: %w", kind, existing.GetName(), err)
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Applied "+kind, kind, klog.KObj(existing))
	return nil
}

// isForeign reads the resource into existing and tells whether it exists
// without app as its controller.
func (r *Reconciler) isForeign(ctx context.Context, app *v1alpha1.Application, existing client.Object) (bool, error) {
	err := r.Get(ctx, client.ObjectKeyFromObject(existing), existing)
	if apierrors.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return !controlledBy(existing, app), nil
}

// leaveAlone reports that app's component would take over a resource it
// doesn't control: in the log, and as a Warning event on app.
func (r *Reconciler) leaveAlone(ctx context.Context, app *v1alpha1.Application, kind string, existing client.Object) {
	ctrl.LoggerFrom(ctx).Info("Left alone a "+kind+" the Application doesn't control", kind, klog.KObj(existing))
	r.Recorder.Eventf(app, existing, core.EventTypeWarning, ConflictReason, "Apply",
		"Left the %s %q unchanged, as this Application doesn't control it", kind, existing.GetName())
}

// ConflictReason is the reason of the event recorded when a component would
// take over a resource its Application doesn't control.
const ConflictReason = "ResourceConflict"

// controlledBy tells whether app is the controller of the resource.
func controlledBy(resource client.Object, app *v1alpha1.Application) bool {
	for _, ref := range resource.GetOwnerReferences() {
		if ref.Controller != nil && *ref.Controller {
			return ref.UID == app.UID
		}
	}
	return false
}

// kindOf returns the kind of Deployment or Service, whose type meta a
// typed object read from the API server lacks.
func kindOf(resource client.Object) string {
	switch resource.(type) {
	case *apps.Deployment:
		return "Deployment"
	case *core.Service:
		return "Service"
	default:
		return fmt.Sprintf("%T", resource)
	}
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
