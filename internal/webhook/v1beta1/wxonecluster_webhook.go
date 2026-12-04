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
var wxoneclusterlog = logf.Log.WithName("wxonecluster-resource")

// SetupWXOneClusterWebhookWithManager registers the webhook for WXOneCluster in the manager.
func SetupWXOneClusterWebhookWithManager(mgr ctrl.Manager) error {
	return ctrl.NewWebhookManagedBy(mgr).For(&infrastructurev1beta1.WXOneCluster{}).
		WithValidator(&WXOneClusterCustomValidator{}).
		WithDefaulter(&WXOneClusterCustomDefaulter{}).
		Complete()
}

// TODO(user): EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!

// +kubebuilder:webhook:path=/mutate-infrastructure-cluster-x-k8s-io-v1beta1-wxonecluster,mutating=true,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=wxoneclusters,verbs=create;update,versions=v1beta1,name=mwxonecluster-v1beta1.kb.io,admissionReviewVersions=v1

// WXOneClusterCustomDefaulter struct is responsible for setting default values on the custom resource of the
// Kind WXOneCluster when those are created or updated.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as it is used only for temporary operations and does not need to be deeply copied.
type WXOneClusterCustomDefaulter struct {
	// TODO(user): Add more fields as needed for defaulting
}

var _ webhook.CustomDefaulter = &WXOneClusterCustomDefaulter{}

// Default implements webhook.CustomDefaulter so a webhook will be registered for the Kind WXOneCluster.
func (d *WXOneClusterCustomDefaulter) Default(ctx context.Context, obj runtime.Object) error {
	wxonecluster, ok := obj.(*infrastructurev1beta1.WXOneCluster)

	if !ok {
		return fmt.Errorf("expected an WXOneCluster object but got %T", obj)
	}
	wxoneclusterlog.Info("Defaulting for WXOneCluster", "name", wxonecluster.GetName())

	// TODO(user): fill in your defaulting logic.

	return nil
}

// TODO(user): change verbs to "verbs=create;update;delete" if you want to enable deletion validation.
// NOTE: The 'path' attribute must follow a specific pattern and should not be modified directly here.
// Modifying the path for an invalid path can cause API server errors; failing to locate the webhook.
// +kubebuilder:webhook:path=/validate-infrastructure-cluster-x-k8s-io-v1beta1-wxonecluster,mutating=false,failurePolicy=fail,sideEffects=None,groups=infrastructure.cluster.x-k8s.io,resources=wxoneclusters,verbs=create;update,versions=v1beta1,name=vwxonecluster-v1beta1.kb.io,admissionReviewVersions=v1

// WXOneClusterCustomValidator struct is responsible for validating the WXOneCluster resource
// when it is created, updated, or deleted.
//
// NOTE: The +kubebuilder:object:generate=false marker prevents controller-gen from generating DeepCopy methods,
// as this struct is used only for temporary operations and does not need to be deeply copied.
type WXOneClusterCustomValidator struct {
	// TODO(user): Add more fields as needed for validation
}

var _ webhook.CustomValidator = &WXOneClusterCustomValidator{}

// ValidateCreate implements webhook.CustomValidator so a webhook will be registered for the type WXOneCluster.
func (v *WXOneClusterCustomValidator) ValidateCreate(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	wxonecluster, ok := obj.(*infrastructurev1beta1.WXOneCluster)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneCluster object but got %T", obj)
	}
	wxoneclusterlog.Info("Validation for WXOneCluster upon creation", "name", wxonecluster.GetName())

	if wxonecluster.Spec.Project.Name != "default" {
		return nil, fmt.Errorf("currently only the project 'default' is supported, you specified %s", wxonecluster.Spec.Project.Name)
	}

	// TODO(user): fill in your validation logic upon object creation.

	return nil, nil
}

// ValidateUpdate implements webhook.CustomValidator so a webhook will be registered for the type WXOneCluster.
func (v *WXOneClusterCustomValidator) ValidateUpdate(ctx context.Context, oldObj, newObj runtime.Object) (admission.Warnings, error) {
	wxonecluster, ok := newObj.(*infrastructurev1beta1.WXOneCluster)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneCluster object for the newObj but got %T", newObj)
	}
	wxoneclusterlog.Info("Validation for WXOneCluster upon update", "name", wxonecluster.GetName())

	oldCluster, ok := oldObj.(*infrastructurev1beta1.WXOneCluster)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneCluster object for the oldObj but got %T", newObj)
	}

	newClusterCopy := wxonecluster.DeepCopy()
	oldClusterCopy := oldCluster.DeepCopy()

	newClusterCopy.Spec.ControlPlaneEndpoint = oldClusterCopy.Spec.ControlPlaneEndpoint

	// resource refs are set once by the controller; they may only be cleared while the object is deleted
	if err := validateResourceRefsUpdate(oldClusterCopy.Spec.ResourceRefs, newClusterCopy.Spec.ResourceRefs, !wxonecluster.DeletionTimestamp.IsZero()); err != nil {
		return nil, err
	}
	newClusterCopy.Spec.ResourceRefs = oldClusterCopy.Spec.ResourceRefs

	if !reflect.DeepEqual(newClusterCopy.Spec, oldClusterCopy.Spec) {
		return nil, fmt.Errorf("modifications to spec are not allowed")
	}

	return nil, nil
}

// ValidateDelete implements webhook.CustomValidator so a webhook will be registered for the type WXOneCluster.
func (v *WXOneClusterCustomValidator) ValidateDelete(ctx context.Context, obj runtime.Object) (admission.Warnings, error) {
	wxonecluster, ok := obj.(*infrastructurev1beta1.WXOneCluster)
	if !ok {
		return nil, fmt.Errorf("expected a WXOneCluster object but got %T", obj)
	}
	wxoneclusterlog.Info("Validation for WXOneCluster upon deletion", "name", wxonecluster.GetName())

	// TODO(user): fill in your validation logic upon object deletion.

	return nil, nil
}

// validateSetOnce allows a ref to be set once (empty -> value), to stay unchanged, or to be
// cleared while the object is being deleted. Any other change is rejected.
func validateSetOnce(name, oldValue, newValue string, deleting bool) error {
	switch {
	case oldValue == newValue:
		return nil
	case oldValue == "":
		return nil
	case newValue == "" && deleting:
		return nil
	default:
		return fmt.Errorf("spec.%s is set once and must not be changed (%q -> %q)", name, oldValue, newValue)
	}
}

func validateResourceRefsUpdate(oldRefs, newRefs *infrastructurev1beta1.WXOneClusterResourceRefs, deleting bool) error {
	if oldRefs == nil {
		oldRefs = &infrastructurev1beta1.WXOneClusterResourceRefs{}
	}
	if newRefs == nil {
		newRefs = &infrastructurev1beta1.WXOneClusterResourceRefs{}
	}
	checks := []struct{ name, o, n string }{
		{"resourceRefs.projectID", oldRefs.ProjectID, newRefs.ProjectID},
		{"resourceRefs.networkID", oldRefs.NetworkID, newRefs.NetworkID},
		{"resourceRefs.subnetID", oldRefs.SubnetID, newRefs.SubnetID},
		{"resourceRefs.floatingIPID", oldRefs.FloatingIPID, newRefs.FloatingIPID},
		{"resourceRefs.floatingIP", oldRefs.FloatingIP, newRefs.FloatingIP},
		{"resourceRefs.sshKeyID", oldRefs.SSHKeyID, newRefs.SSHKeyID},
	}
	for _, c := range checks {
		if err := validateSetOnce(c.name, c.o, c.n, deleting); err != nil {
			return err
		}
	}
	return nil
}
