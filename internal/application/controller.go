// Package application reconciles Applications: it writes the resources of
// their components with server-side apply, owned by the Application
// (ADR-0007), and reports whether they are ready in its status (ADR-0016).
package application

import (
	"context"
	"encoding/json"
	"fmt"

	apps "k8s.io/api/apps/v1"
	core "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	meta "k8s.io/client-go/applyconfigurations/meta/v1"
	"k8s.io/client-go/tools/events"
	"k8s.io/klog/v2"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/testinfected/kogg/api/v1alpha1"
	"github.com/testinfected/kogg/internal/component/stateless"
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

// +kubebuilder:rbac:groups=kogg.io,resources=applications,verbs=get;list;watch
// +kubebuilder:rbac:groups=kogg.io,resources=applications/status,verbs=get;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;patch
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;patch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// Reconcile applies the resources of each component of the Application, and
// reports whether they are ready in its status.
func (r *Reconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	var app v1alpha1.Application
	if err := r.Get(ctx, req.NamespacedName, &app); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	components, err := r.reconcileComponents(ctx, &app)
	if namespaceTerminating(err) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left alone an Application whose namespace is being deleted")
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.reportStatus(ctx, &app, components)
}

// namespaceTerminating tells whether err is the refusal to create a resource
// in a namespace being deleted. Its resources may go before their
// Application, which then can't create them again. That is no error: the
// Application goes too.
func namespaceTerminating(err error) bool {
	return apierrors.HasStatusCause(err, core.NamespaceTerminatingCause)
}

// reconcileComponents applies the resources of each component of app, and
// returns the status of each, in their order.
func (r *Reconciler) reconcileComponents(ctx context.Context, app *v1alpha1.Application) ([]v1alpha1.ComponentStatus, error) {
	components := make([]v1alpha1.ComponentStatus, 0, len(app.Spec.Components))
	for _, c := range app.Spec.Components {
		status, err := r.reconcileComponent(ctx, app, c)
		if err != nil {
			return nil, err
		}
		components = append(components, status)
	}
	return components, nil
}

// reportStatus writes the status of app, unless it is the one stored, so a
// status write doesn't start another one (ADR-0016). The optimistic lock
// fails the write if app, read from the cache, is stale. That is no error:
// the newer Application is on its way to the cache, and its arrival
// reconciles it again.
func (r *Reconciler) reportStatus(ctx context.Context, app *v1alpha1.Application, components []v1alpha1.ComponentStatus) error {
	stored := app.DeepCopy()
	app.Status = status(app, components)
	if equality.Semantic.DeepEqual(stored.Status, app.Status) {
		return nil
	}
	err := r.Status().Patch(ctx, app, client.MergeFromWithOptions(stored, client.MergeFromWithOptimisticLock{}))
	if apierrors.IsConflict(err) {
		ctrl.LoggerFrom(ctx).V(1).Info("Left the status of a stale Application to the next reconcile")
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to write the status: %w", err)
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Updated the status of Application")
	return nil
}

// reconcileComponent applies the resources of component c, and returns its
// status. A component whose Deployment is foreign is not ready.
func (r *Reconciler) reconcileComponent(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component) (v1alpha1.ComponentStatus, error) {
	deployment := stateless.Deployment(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
	deployed, err := r.applyResources(ctx, app, c, deployment)
	if err != nil || !deployed {
		return v1alpha1.ComponentStatus{Name: c.Name}, err
	}
	return componentStatus(c, deployment)
}

// applyResources applies deployment, the Deployment of component c, and its
// Service when it is exposed. It tells whether the Deployment was applied:
// it isn't when a foreign one has its name.
func (r *Reconciler) applyResources(ctx context.Context, app *v1alpha1.Application, c v1alpha1.Component, deployment runtime.ApplyConfiguration) (bool, error) {
	deployed, err := r.apply(ctx, app, &apps.Deployment{Name: c.Name, Namespace: app.Namespace}, deployment)
	if err != nil || !stateless.Exposed(c) {
		return deployed, err
	}
	service := stateless.Service(app.Name, app.Namespace, c).WithOwnerReferences(ownerReference(app))
	_, err = r.apply(ctx, app, &core.Service{Name: c.Name, Namespace: app.Namespace}, service)
	return deployed, err
}

// componentStatus returns the status of component c from its Deployment, as
// the apply returned it.
func componentStatus(c v1alpha1.Component, applied runtime.ApplyConfiguration) (v1alpha1.ComponentStatus, error) {
	var deployment apps.Deployment
	if err := decode(applied, &deployment); err != nil {
		return v1alpha1.ComponentStatus{Name: c.Name}, fmt.Errorf("failed to read the applied Deployment of component %q: %w", c.Name, err)
	}
	return stateless.Status(c, &deployment), nil
}

// decode reads the response of an apply, which the client stored in the
// apply configuration, into a typed object: the resource as the API server
// stored it, with its generation and status. The cache may not have it yet.
func decode(applied runtime.ApplyConfiguration, into client.Object) error {
	data, err := json.Marshal(applied)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, into)
}

// apply applies a resource of a component with server-side apply, as
// Kogg, taking over the fields others changed, and tells whether it did.
// A resource of that name the Application doesn't control is left alone.
// The client stores the applied resource in resource.
func (r *Reconciler) apply(ctx context.Context, app *v1alpha1.Application, existing client.Object, resource runtime.ApplyConfiguration) (bool, error) {
	kind := kindOf(existing)
	foreign, err := r.isForeign(ctx, app, existing)
	if err != nil {
		return false, fmt.Errorf("failed to read the %s of component %q: %w", kind, existing.GetName(), err)
	}
	if foreign {
		r.leaveAlone(ctx, app, kind, existing)
		return false, nil
	}
	if err := r.Apply(ctx, resource, client.FieldOwner(v1alpha1.Manager), client.ForceOwnership); err != nil {
		return false, fmt.Errorf("failed to apply the %s of component %q: %w", kind, existing.GetName(), err)
	}
	ctrl.LoggerFrom(ctx).V(1).Info("Applied "+kind, kind, klog.KObj(existing))
	return true, nil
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
