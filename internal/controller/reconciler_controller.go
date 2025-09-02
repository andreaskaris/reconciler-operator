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

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/andreaskaris/reconciler-operator/api/v1alpha1"
	testv1alpha1 "github.com/andreaskaris/reconciler-operator/api/v1alpha1"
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

	// TODO(user): your logic here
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

	desiredDeployment, err := r.getReconcilerDeployment(reconciler)
	if err != nil {
		return ctrl.Result{}, err
	}

	logger.Info("deployment is", "deployment", desiredDeployment)

	currentDeployment := &appsv1.Deployment{}
	namespacedName := types.NamespacedName{Name: desiredDeployment.Name, Namespace: desiredDeployment.Namespace}
	if err = r.Get(ctx, namespacedName, currentDeployment); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("creating deployment", "deployment", desiredDeployment)
			if err := r.Create(ctx, desiredDeployment); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, nil
		}
		// Error reading the object - requeue the request.
		logger.Error(err, "Failed to get deployment")
		return ctrl.Result{}, err
	}

	// Patch the deployment here!
	desiredDeployment, err = r.getReconcilerDeploymentPatch(reconciler)
	if err != nil {
		return ctrl.Result{}, err
	}
	desiredDeployment.APIVersion = "apps/v1"
	desiredDeployment.Kind = "Deployment"
	logger.Info("patching deployment", "deployment", desiredDeployment)
	if err := r.Patch(ctx, desiredDeployment, client.Apply, client.ForceOwnership, client.FieldOwner(r.Name)); err != nil {
		return ctrl.Result{}, err
	}

	return ctrl.Result{}, nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *ReconcilerReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&testv1alpha1.Reconciler{}).
		Named("reconciler").
		Complete(r)
}

// deploymentForMemcached returns a Memcached Deployment object
func (r *ReconcilerReconciler) getReconcilerDeploymentPatch(
	reconciler *v1alpha1.Reconciler) (*appsv1.Deployment, error) {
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
	return dep, nil
}

// deploymentForMemcached returns a Memcached Deployment object
func (r *ReconcilerReconciler) getReconcilerDeployment(
	reconciler *v1alpha1.Reconciler) (*appsv1.Deployment, error) {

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

	// Set the ownerRef for the Deployment
	// More info: https://kubernetes.io/docs/concepts/overview/working-with-objects/owners-dependents/
	if err := ctrl.SetControllerReference(reconciler, dep, r.Scheme); err != nil {
		return nil, err
	}
	return dep, nil
}
