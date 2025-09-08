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

package v1alpha1

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	testv1alpha1 "github.com/andreaskaris/reconciler-operator/api/v1alpha1"
)

// nolint:unused
// log is for logging in this package.
var reconcilerlog = logf.Log.WithName("reconciler-resource")

// SetupReconcilerWebhookWithManager registers the webhook for Reconciler in the manager.
func SetupReconcilerWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).For(&testv1alpha1.Reconciler{}).
		WithValidator(&ReconcilerCustomValidator{
			MinReplicaCount: 2,
		}).
		WithDefaulter(&ReconcilerCustomDefaulter{
			MinReplicaCount:     2,
			DefaultReplicaCount: 2,
		}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-test-example-com-v1alpha1-reconciler,mutating=true,failurePolicy=ignore,sideEffects=None,groups=test.example.com,resources=reconcilers,verbs=create;update,versions=v1alpha1,name=mreconciler-v1alpha1.kb.io,admissionReviewVersions=v1

// ReconcilerCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind Reconciler when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type ReconcilerCustomDefaulter struct {
	DefaultReplicaCount int32
	MinReplicaCount     int32
}

var _ webhook.CustomDefaulter = &ReconcilerCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind Reconciler.
func (d *ReconcilerCustomDefaulter) Default(_ context.Context, obj runtime.Object) error {
	reconciler, ok := obj.(*testv1alpha1.Reconciler)
	if !ok {
		return fmt.Errorf("expected an Reconciler object but got %T", obj)
	}

	if reconciler.Spec.Replicas <= d.MinReplicaCount {
		reconcilerlog.Info("Defaulting for Reconciler", "name", reconciler.GetName(), "DefaultReplicaCount", d.DefaultReplicaCount)
		reconciler.Spec.Replicas = d.DefaultReplicaCount
	}

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: The 'path' attribute must follow a specific pattern and should not be modified directly here.
// Modifying the path for an invalid path can cause API server errors; failing to locate the webhook.
// +kubebuilder:webhook:path=/validate-test-example-com-v1alpha1-reconciler,mutating=false,failurePolicy=ignore,sideEffects=None,groups=test.example.com,resources=reconcilers,verbs=create;update,versions=v1alpha1,name=vreconciler-v1alpha1.kb.io,admissionReviewVersions=v1

// ReconcilerCustomValidator struct is responsible for validating the Reconciler resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type ReconcilerCustomValidator struct {
	MinReplicaCount int32
}

var _ webhook.CustomValidator = &ReconcilerCustomValidator{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type Reconciler.
func (v *ReconcilerCustomValidator) ValidateCreate(_ context.Context, obj runtime.Object) (admission.Warnings, error) {
	reconciler, ok := obj.(*testv1alpha1.Reconciler)
	if !ok {
		return nil, fmt.Errorf("expected a Reconciler object but got %T", obj)
	}
	reconcilerlog.Info("Validation for Reconciler upon creation", "name", reconciler.GetName())

	return nil, v.validateReconciler(reconciler)
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type Reconciler.
func (v *ReconcilerCustomValidator) ValidateUpdate(_ context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	reconciler, ok := newObj.(*testv1alpha1.Reconciler)
	if !ok {
		return nil, fmt.Errorf("expected a Reconciler object for the newObj but got %T", newObj)
	}
	reconcilerlog.Info("Validation for Reconciler upon update", "name", reconciler.GetName())

	return nil, v.validateReconciler(reconciler)
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type Reconciler.
func (v *ReconcilerCustomValidator) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	reconciler, ok := obj.(*testv1alpha1.Reconciler)
	if !ok {
		return nil, fmt.Errorf("expected a Reconciler object but got %T", obj)
	}
	reconcilerlog.Info("Validation for Reconciler upon deletion", "name", reconciler.GetName())

	return nil, nil
}

// Validate the mutations again, here: https://kubernetes.io/docs/concepts/cluster-administration/admission-webhooks-good-practices/#validate-mutations
func (v *ReconcilerCustomValidator) validateReconciler(reconciler *testv1alpha1.Reconciler) error {
	if reconciler == nil {
		return fmt.Errorf("nil reconciler provided")
	}
	if reconciler.Spec.Replicas < v.MinReplicaCount {
		return fmt.Errorf("invalid replica count, %q cannot be < %d", reconciler.Spec.Replicas, v.MinReplicaCount)
	}
	return nil
}
