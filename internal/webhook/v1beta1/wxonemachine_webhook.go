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

package v1beta1

import (
	"context"
	"fmt"
	"reflect"

	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/webhook"
	"sigs.k8s.io/controller-runtime/pkg/webhook/admission"

	infrastructurev1beta1 "github.com/wx-one/cluster-api-provider-wxone/api/v1beta1"
)

// nolint:unused
// log is for logging in this package.
var wxonemachinelog = logf.Log.WithName("wxonemachine-resource")

// SetupWXOneMachineWebhookWithManager registers the webhook for WXOneMachine in the manager.
func SetupWXOneMachineWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).For(&infrastructurev1beta1.WXOneMachine{}).
		WithValidator(&WXOneMachineCustomValidator{}).
		WithDefaulter(&WXOneMachineCustomDefaulter{}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-infrastructure-cluster-x-k8s-io-v1beta1-wxonemachine,mutating=true,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=wxonemachines,verbs=create;update,versions=v1beta1,name=mwxonemachine-v1beta1.kb.io,admissionReviewVersions=v1

// WXOneMachineCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind WXOneMachine when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type WXOneMachineCustomDefaulter struct {
	// TODO(user): Add more fields as needed for defaulting
}

var _ webhook.CustomDefaulter = &WXOneMachineCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind WXOneMachine.
func (d *WXOneMachineCustomDefaulter) Default(ctx context.Context, obj runtime.Object) error {
	wxonemachine, ok := obj.(*infrastructurev1beta1.WXOneMachine)

	if !ok {
		return fmt.Errorf("expected an WXOneMachine object but got %T", obj)
	}
	wxonemachinelog.Info("Defaulting for WXOneMachine", "name", wxonemachine.GetName())

	// TODO(user): fill in your defaulting logic.

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: The 'path' attribute must follow a specific pattern and should not be modified directly here.
// Modifying the path for an invalid path can cause API server errors; failing to locate the webhook.
// +kubebuilder:webhook:path=/validate-infrastructure-cluster-x-k8s-io-v1beta1-wxonemachine,mutating=false,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=wxonemachines,verbs=create;update,versions=v1beta1,name=vwxonemachine-v1beta1.kb.io,admissionReviewVersions=v1

// WXOneMachineCustomValidator struct is responsible for validating the WXOneMachine resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type WXOneMachineCustomValidator struct {
	// TODO(user): Add more fields as needed for validation
}

var _ webhook.CustomValidator = &WXOneMachineCustomValidator{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type WXOneMachine.
func (v *WXOneMachineCustomValidator) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	wxonemachine, ok := obj.(*infrastructurev1beta1.WXOneMachine)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneMachine object but got %T", obj)
	}
	wxonemachinelog.Info("Validation for WXOneMachine upon creation", "name", wxonemachine.GetName())

	// TODO(user): fill in your validation logic upon object creation.

	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type WXOneMachine.
func (v *WXOneMachineCustomValidator) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	wxonemachine, ok := newObj.(*infrastructurev1beta1.WXOneMachine)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneMachine object for the newObj but got %T", newObj)
	}
	wxonemachinelog.Info("Validation for WXOneMachine upon update", "name", wxonemachine.GetName())

	oldMachine, ok := oldObj.(*infrastructurev1beta1.WXOneMachine)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneMachine object for the oldObj but got %T", newObj)
	}

	newMachineCopy := wxonemachine.DeepCopy()
	oldMachineCopy := oldMachine.DeepCopy()

	newMachineCopy.Spec.ProviderID = oldMachineCopy.Spec.ProviderID

	// the floating IP attachment ref is set once by the controller; it may only be cleared while the object is deleted
	if err := validateSetOnce("floatingIPAttachmentID", oldMachineCopy.Spec.FloatingIPAttachmentID, newMachineCopy.Spec.FloatingIPAttachmentID, !wxonemachine.DeletionTimestamp.IsZero()); err != nil {
		return nil, err
	}
	newMachineCopy.Spec.FloatingIPAttachmentID = oldMachineCopy.Spec.FloatingIPAttachmentID

	if !reflect.DeepEqual(newMachineCopy.Spec, oldMachineCopy.Spec) {
		return nil, fmt.Errorf("modifications to spec are not allowed")
	}

	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type WXOneMachine.
func (v *WXOneMachineCustomValidator) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	wxonemachine, ok := obj.(*infrastructurev1beta1.WXOneMachine)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneMachine object but got %T", obj)
	}
	wxonemachinelog.Info("Validation for WXOneMachine upon deletion", "name", wxonemachine.GetName())

	// TODO(user): fill in your validation logic upon object deletion.

	return nil, nil
}
