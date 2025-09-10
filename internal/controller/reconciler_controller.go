/*
Copyright 2025.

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
	"fmt"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	"github.com/andreaskaris/reconciler-operator/api/v1alpha1"
)

type status int

const (
	_ status = iota
	unknown
	reconciledProgressing
	reconciledReady

	available   = "Available"
	progressing = "Progressing"
)

// ReconcilerReconciler reconciles a Reconciler object
type ReconcilerReconciler struct {
	client.Client
	Scheme   *runtime.Scheme
	Recorder record.EventRecorder
	Name     string
}

// +kubebuilder:rbac:groups=test.example.com,resources=reconcilers,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=test.example.com,resources=reconcilers/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=test.example.com,resources=reconcilers/finalizers,verbs=update
// +kubebuilder:rbac:groups=core,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=namespaces,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
// TODO(user): Modify the Reconcile function to compare the state specified by
// the Reconciler object against the actual cluster state, and then
// perform operations to make the cluster state reflect the state specified by
// the user.
//
// For more details, check Reconcile and its Result here:
// - https://pkg.go.dev/sigs.k8s.io/controller-runtime@v0.21.0/pkg/reconcile
func (r *ReconcilerReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := logf.FromContext(ctx)

	logger.Info("reconciler was called")
	reconciler := &v1alpha1.Reconciler{}
	err := r.Get(ctx, req.NamespacedName, reconciler)
	if err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("reconciler resource not found. Ignoring since object must be deleted")
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		logger.Error(err, "Failed to get reconciler")
		return ctrl.Result{}, err
	}

	// If we haven't added any conditions, yet, set them to unknown.
	if len(reconciler.Status.Conditions) == 0 {
		if err := r.setStatusConditions(ctx, reconciler, unknown); err != nil {
			return ctrl.Result{}, err
		}
	}

	// Get our desired deployment.
	desiredNS, desiredDeployment, err := r.getReconcilerDeployment(reconciler)
	if err != nil {
		return ctrl.Result{}, err
	}

	// Retrieve existing namespace and create it if it does not exist.
	currentNS := &corev1.Namespace{}
	namespacedName := types.NamespacedName{Name: desiredNS.Name}
	if err = r.Get(ctx, namespacedName, currentNS); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("creating namespace", "namespace", desiredNS)
			if err := r.Create(ctx, desiredNS); err != nil {
				return ctrl.Result{}, err
			}
		} else {
			// Error reading the object - requeue the request.
			logger.Error(err, "Failed to get deployment")
			return ctrl.Result{}, err
		}
	}

	// Retrieve existing deployment and create it if it does not exist.
	currentDeployment := &appsv1.Deployment{}
	namespacedName = types.NamespacedName{Name: desiredDeployment.Name, Namespace: desiredDeployment.Namespace}
	if err = r.Get(ctx, namespacedName, currentDeployment); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("creating deployment", "deployment", desiredDeployment)
			if err := r.Create(ctx, desiredDeployment); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, r.setStatusConditions(ctx, reconciler, reconciledProgressing)
		}
		// Error reading the object - requeue the request.
		logger.Error(err, "Failed to get deployment")
		return ctrl.Result{}, err
	}

	logger.Info("replica counts", "currentDeployment", currentDeployment.Spec.Replicas, "desiredDeployment", desiredDeployment.Spec.Replicas)

	// Check if the current deployment's replica count matches our expectation.
	if r.equalsDeployments(ctx, currentDeployment, desiredDeployment) {
		// Nothing to do for us.
		logger.Info("deployment is already in desired state")

		// But we still must check the status of the deployment.
		for _, condition := range currentDeployment.Status.Conditions {
			if condition.Type == available && condition.Status == corev1.ConditionStatus(metav1.ConditionTrue) {
				return ctrl.Result{}, r.setStatusConditions(ctx, reconciler, reconciledReady)
			}
		}
		return ctrl.Result{}, r.setStatusConditions(ctx, reconciler, reconciledProgressing)
	}

	// Otherwise, patch the deployment's replica count.
	desiredDeployment = r.getReconcilerDeploymentPatch(reconciler)
	logger.Info("patching deployment", "deployment", desiredDeployment)
	if err := r.Patch(ctx, desiredDeployment, client.Apply, client.ForceOwnership, client.FieldOwner(r.Name)); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, r.setStatusConditions(ctx, reconciler, reconciledProgressing)
}

// SetupWithManager sets up the controller with the Manager.
func (r *ReconcilerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&v1alpha1.Reconciler{}).
		Owns(&appsv1.Deployment{}).
		Named("reconciler").
		WithEventFilter(testPredicate()).
		Complete(r)
}

func testPredicate() predicate.Predicate {
	logger := logf.FromContext(context.TODO())

	return predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			logger.Info("inside predicate CreateFunc", e.Object.GetNamespace(), e.Object.GetName())
			return true
		},
	}
}

// setStatusConditions will fetch and thus update the provided reconciler again after its done.
func (r *ReconcilerReconciler) setStatusConditions(ctx context.Context, reconciler *v1alpha1.Reconciler, status status) error {
	if r == nil {
		return fmt.Errorf("object ReconcilerReconciler r is nil")
	}
	if reconciler == nil {
		return fmt.Errorf("object Reconciler reconciler is nil")
	}
	if r.Recorder == nil {
		return fmt.Errorf("object Recorder is nil")
	}

	logger := logf.FromContext(ctx)

	switch status {
	case unknown:
		logger.V(1).Info("setting condition unknown")
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: progressing, Status: metav1.ConditionUnknown, Reason: "Startup", Message: "Unknown state"})
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: available, Status: metav1.ConditionUnknown, Reason: "Startup", Message: "Unknown state"})
	case reconciledProgressing:
		logger.V(1).Info("setting condition in progress")
		message := "Reconciliation in progress"
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: progressing, Status: metav1.ConditionTrue, Reason: "ReconcileStarted", Message: message})
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: available, Status: metav1.ConditionFalse, Reason: "ReconcileStarted", Message: message})
		r.Recorder.Event(reconciler, "Normal", progressing, message)
	case reconciledReady:
		logger.V(1).Info("setting condition available")
		message := "Reconciliation run completed"
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: progressing, Status: metav1.ConditionFalse, Reason: "ReconcileComplete", Message: message})
		meta.SetStatusCondition(&reconciler.Status.Conditions, metav1.Condition{Type: available, Status: metav1.ConditionTrue, Reason: "ReconcileComplete", Message: message})
		r.Recorder.Event(reconciler, "Normal", available, message)
	default:
		return fmt.Errorf("invalid status condition, %q", status)
	}
	if err := r.Status().Update(ctx, reconciler); err != nil {
		return err
	}
	return r.Get(ctx, types.NamespacedName{Namespace: reconciler.Namespace, Name: reconciler.Name}, reconciler)
}

func (r *ReconcilerReconciler) equalsDeployments(ctx context.Context, d1, d2 *appsv1.Deployment) bool {
	logger := logf.FromContext(ctx)

	var r1, r2 int32
	if d1.Spec.Replicas != nil {
		r1 = *d1.Spec.Replicas
	}
	if d2.Spec.Replicas != nil {
		r2 = *d2.Spec.Replicas
	}

	logger.Info("comparing deployments", "want replicas", r1, "have replicas", r2)
	return r1 == r2
}

func (r *ReconcilerReconciler) getReconcilerDeploymentPatch(reconciler *v1alpha1.Reconciler) *appsv1.Deployment {
	ls := map[string]string{
		"app": "reconciler-deployment",
	}

	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      reconciler.Spec.Name,
			Namespace: reconciler.Spec.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &reconciler.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: ls,
			},
		},
	}
	dep.APIVersion = "apps/v1"
	dep.Kind = "Deployment"

	return dep
}

func (r *ReconcilerReconciler) getReconcilerDeployment(
	reconciler *v1alpha1.Reconciler) (*corev1.Namespace, *appsv1.Deployment, error) {

	ls := map[string]string{
		"app": "reconciler-deployment",
	}

	containerimage := "nicolaka/netshoot"
	containerName := "netshoot"

	dep := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      reconciler.Spec.Name,
			Namespace: reconciler.Spec.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: &reconciler.Spec.Replicas,
			Selector: &metav1.LabelSelector{
				MatchLabels: ls,
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: ls,
				},
				Spec: corev1.PodSpec{
					SecurityContext: &corev1.PodSecurityContext{
						RunAsNonRoot: ptr.To(true),
						SeccompProfile: &corev1.SeccompProfile{
							Type: corev1.SeccompProfileTypeRuntimeDefault,
						},
					},
					Containers: []corev1.Container{{
						Image:           containerimage,
						Name:            containerName,
						ImagePullPolicy: corev1.PullIfNotPresent,
						SecurityContext: &corev1.SecurityContext{
							RunAsNonRoot:             ptr.To(false),
							RunAsUser:                ptr.To(int64(1001)),
							AllowPrivilegeEscalation: ptr.To(false),
							Capabilities: &corev1.Capabilities{
								Drop: []corev1.Capability{
									"ALL",
								},
							},
						},
						Command: []string{"sleep", "infinity"},
					}},
				},
			},
		},
	}

	ns := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: reconciler.Spec.Name,
		},
	}

	// Set the ownerRef for the Deployment
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/
	if err := ctrl.SetControllerReference(reconciler, dep, r.Scheme); err != nil {
		return nil, nil, err
	}
	dep.APIVersion = "apps/v1"
	dep.Kind = "Deployment"

	return ns, dep, nil
}
