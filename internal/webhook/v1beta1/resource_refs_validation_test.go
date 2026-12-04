/*
Copyright 2024.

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
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	infrastructurev1beta1 "github.com/wx-one/cluster-api-provider-wxone/api/v1beta1"
)

func TestValidateSetOnce(t *testing.T) {
	cases := []struct {
		name     string
		old, new string
		deleting bool
		wantErr  bool
	}{
		{"unchanged empty", "", "", false, false},
		{"unchanged set", "a", "a", false, false},
		{"set once", "", "a", false, false},
		{"change rejected", "a", "b", false, true},
		{"clear rejected", "a", "", false, true},
		{"clear while deleting", "a", "", true, false},
		{"change while deleting rejected", "a", "b", true, true},
	}
	for _, c := range cases {
		err := validateSetOnce("x", c.old, c.new, c.deleting)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: got err=%v, wantErr=%v", c.name, err, c.wantErr)
		}
	}
}

func TestWXOneClusterValidateUpdateResourceRefs(t *testing.T) {
	v := &WXOneClusterCustomValidator{}
	oldObj := &infrastructurev1beta1.WXOneCluster{}
	newObj := oldObj.DeepCopy()
	newObj.Spec.ResourceRefs = &infrastructurev1beta1.WXOneClusterResourceRefs{NetworkID: "n"}

	if _, err := v.ValidateUpdate(context.Background(), oldObj, newObj); err != nil {
		t.Fatalf("setting a ref once must be allowed: %v", err)
	}

	changed := newObj.DeepCopy()
	changed.Spec.ResourceRefs.NetworkID = "other"
	if _, err := v.ValidateUpdate(context.Background(), newObj, changed); err == nil {
		t.Fatal("changing a set ref must be rejected")
	}

	otherSpec := newObj.DeepCopy()
	otherSpec.Spec.AvailabilityZone = "wx_dus_1"
	if _, err := v.ValidateUpdate(context.Background(), newObj, otherSpec); err == nil {
		t.Fatal("other spec changes must still be rejected")
	}

	cleared := newObj.DeepCopy()
	cleared.Spec.ResourceRefs.NetworkID = ""
	if _, err := v.ValidateUpdate(context.Background(), newObj, cleared); err == nil {
		t.Fatal("clearing a ref outside of deletion must be rejected")
	}
	now := metav1.Now()
	cleared.DeletionTimestamp = &now
	if _, err := v.ValidateUpdate(context.Background(), newObj, cleared); err != nil {
		t.Fatalf("clearing a ref during deletion must be allowed: %v", err)
	}
}

func TestWXOneMachineValidateUpdateFloatingIPAttachment(t *testing.T) {
	v := &WXOneMachineCustomValidator{}
	oldObj := &infrastructurev1beta1.WXOneMachine{}
	newObj := oldObj.DeepCopy()
	newObj.Spec.FloatingIPAttachmentID = "fa"

	if _, err := v.ValidateUpdate(context.Background(), oldObj, newObj); err != nil {
		t.Fatalf("setting the attachment ref once must be allowed: %v", err)
	}

	changed := newObj.DeepCopy()
	changed.Spec.FloatingIPAttachmentID = "other"
	if _, err := v.ValidateUpdate(context.Background(), newObj, changed); err == nil {
		t.Fatal("changing a set attachment ref must be rejected")
	}

	otherSpec := newObj.DeepCopy()
	otherSpec.Spec.Flavor.Name = "bigger"
	if _, err := v.ValidateUpdate(context.Background(), newObj, otherSpec); err == nil {
		t.Fatal("other spec changes must still be rejected")
	}
}
