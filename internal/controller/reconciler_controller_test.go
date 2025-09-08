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

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	testv1alpha1 "github.com/andreaskaris/reconciler-operator/api/v1alpha1"
)

var _ = Describe("Reconciler Controller", func() {
	Context("When reconciling a resource", func() {
		const resourceName = "test-resource"

		ctx := context.Background()

		var fakeRecorder record.EventRecorder
		var reconcilerResource *testv1alpha1.Reconciler

		typeNamespacedName := types.NamespacedName{
			Name:      resourceName,
			Namespace: "default", // TODO(user):Modify as needed
		}
		reconciler := &testv1alpha1.Reconciler{}

		BeforeEach(func() {
			By("creating the custom resource for the Kind Reconciler")
			err := k8sClient.Get(ctx, typeNamespacedName, reconciler)
			if err != nil && errors.IsNotFound(err) {
				reconcilerResource = &testv1alpha1.Reconciler{
					ObjectMeta: metav1.ObjectMeta{
						Name: resourceName,
					},
				}
				Expect(k8sClient.Create(ctx, reconcilerResource)).To(Succeed())
			}

			fakeRecorder = record.NewFakeRecorder(100)
		})

		AfterEach(func() {
			// TODO(user): Cleanup logic after each test, like removing the resource instance.
			resource := &testv1alpha1.Reconciler{}
			err := k8sClient.Get(ctx, typeNamespacedName, resource)
			Expect(err).NotTo(HaveOccurred())

			By("Cleanup the specific resource instance Reconciler")
			Expect(k8sClient.Delete(ctx, resource)).To(Succeed())
		})

		It("should successfully reconcile the resource", func() {
			By("Reconciling the created resource")
			controllerReconciler := &ReconcilerReconciler{
				Client:   k8sClient,
				Scheme:   k8sClient.Scheme(),
				Recorder: fakeRecorder,
			}

			_, err := controllerReconciler.Reconcile(ctx, reconcile.Request{
				NamespacedName: typeNamespacedName,
			})
			Expect(err).NotTo(HaveOccurred())

			By("Retrieving the namespace")
			nsNamespacedName := types.NamespacedName{
				Name: reconcilerResource.Spec.Namespace,
			}
			ns := &corev1.Namespace{}
			err = k8sClient.Get(ctx, nsNamespacedName, ns)
			Expect(err).NotTo(HaveOccurred())

			By("Retrieving the deployment")
			depNamespacedName := types.NamespacedName{
				Name:      reconcilerResource.Spec.Name,
				Namespace: reconcilerResource.Spec.Namespace,
			}
			deployment := &appsv1.Deployment{}
			err = k8sClient.Get(ctx, depNamespacedName, deployment)
			Expect(err).NotTo(HaveOccurred())

			// Get the deployment again.
			By("Retrieving the Reconciler resource again")
			err = k8sClient.Get(ctx, typeNamespacedName, reconciler)
			Expect(err).NotTo(HaveOccurred())
			message := "Reconciliation in progress"
			reason := "ReconcileStarted"
			Expect(containsCondition(
				reconciler.Status.Conditions,
				metav1.Condition{Type: progressing, Status: metav1.ConditionTrue, Reason: reason, Message: message},
			)).To(BeTrue())
			Expect(containsCondition(
				reconciler.Status.Conditions,
				metav1.Condition{Type: available, Status: metav1.ConditionFalse, Reason: reason, Message: message},
			)).To(BeTrue())
		})
	})
})

func containsCondition(conditions []metav1.Condition, condition metav1.Condition) bool {
	for _, c := range conditions {
		if c.Type == condition.Type &&
			c.Status == condition.Status &&
			c.Reason == condition.Reason &&
			c.Message == condition.Message {
			return true
		}
	}

	return false
}
