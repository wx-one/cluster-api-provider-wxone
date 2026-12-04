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

package controller

import (
	"testing"

	"k8s.io/utils/ptr"

	infrav1 "github.com/wx-one/cluster-api-provider-wxone/api/v1beta1"
)

func TestResourceRefsClusterRestoreFromSpec(t *testing.T) {
	c := &infrav1.WXOneCluster{}
	c.Spec.ResourceRefs = &infrav1.WXOneClusterResourceRefs{
		ProjectID: "p", NetworkID: "n", SubnetID: "s", FloatingIPID: "f", FloatingIP: "1.2.3.4", SSHKeyID: "k",
	}

	changed, err := syncClusterResourceRefs(c)
	if err != nil || !changed {
		t.Fatalf("expected change without error, got changed=%v err=%v", changed, err)
	}
	st := c.Status
	if st.Project.ResourceID != "p" || st.Network.ResourceID != "n" || st.Network.SubnetReference.ResourceID != "s" ||
		st.FloatingIP.ResourceID != "f" || st.FloatingIP.IP != "1.2.3.4" || st.SSHKey.ResourceID != "k" {
		t.Fatalf("status not restored from spec: %+v", st)
	}
}

func TestResourceRefsClusterBackfillSpec(t *testing.T) {
	c := &infrav1.WXOneCluster{}
	c.Status.Project.ResourceID = "p"
	c.Status.Network.ResourceID = "n"
	c.Status.Network.SubnetReference.ResourceID = "s"
	c.Status.FloatingIP.ResourceID = "f"
	c.Status.FloatingIP.IP = "1.2.3.4"
	c.Status.SSHKey.ResourceID = "k"

	changed, err := syncClusterResourceRefs(c)
	if err != nil || !changed {
		t.Fatalf("expected change without error, got changed=%v err=%v", changed, err)
	}
	want := infrav1.WXOneClusterResourceRefs{
		ProjectID: "p", NetworkID: "n", SubnetID: "s", FloatingIPID: "f", FloatingIP: "1.2.3.4", SSHKeyID: "k",
	}
	if c.Spec.ResourceRefs == nil || *c.Spec.ResourceRefs != want {
		t.Fatalf("spec not backfilled: %+v", c.Spec.ResourceRefs)
	}

	changed, err = syncClusterResourceRefs(c)
	if err != nil || changed {
		t.Fatalf("second sync must be a no-op, got changed=%v err=%v", changed, err)
	}
}

func TestResourceRefsClusterConflictChangesNothing(t *testing.T) {
	c := &infrav1.WXOneCluster{}
	c.Spec.ResourceRefs = &infrav1.WXOneClusterResourceRefs{ProjectID: "p", NetworkID: "n1"}
	c.Status.Network.ResourceID = "n2"

	if _, err := syncClusterResourceRefs(c); err == nil {
		t.Fatal("expected an error on conflicting refs")
	}
	if c.Status.Project.ResourceID != "" {
		t.Fatal("a conflict must not change anything")
	}
}

func TestResourceRefsClusterEmpty(t *testing.T) {
	c := &infrav1.WXOneCluster{}
	changed, err := syncClusterResourceRefs(c)
	if err != nil || changed || c.Spec.ResourceRefs != nil {
		t.Fatalf("empty cluster must stay untouched, got changed=%v err=%v refs=%+v", changed, err, c.Spec.ResourceRefs)
	}
}

func TestResourceRefsMachineRestoreInstanceFromProviderID(t *testing.T) {
	m := &infrav1.WXOneMachine{}
	m.Spec.ProviderID = ptr.To("wxone://1ce42aa8-0a82-462e-b5ba-506b1e5ee08e")
	m.Spec.FloatingIPAttachmentID = "fa"

	changed, err := syncMachineResourceRefs(m)
	if err != nil || !changed {
		t.Fatalf("expected change without error, got changed=%v err=%v", changed, err)
	}
	if m.Status.Instance.ResourceID != "1ce42aa8-0a82-462e-b5ba-506b1e5ee08e" {
		t.Fatalf("instance not restored: %q", m.Status.Instance.ResourceID)
	}
	if m.Status.FloatingIPAttachement.ResourceID != "fa" {
		t.Fatalf("floating IP attachment not restored: %q", m.Status.FloatingIPAttachement.ResourceID)
	}
}

func TestResourceRefsMachineBackfillAttachment(t *testing.T) {
	m := &infrav1.WXOneMachine{}
	m.Spec.ProviderID = ptr.To("wxone://abc")
	m.Status.Instance.ResourceID = "abc"
	m.Status.FloatingIPAttachement.ResourceID = "fa"

	changed, err := syncMachineResourceRefs(m)
	if err != nil || !changed || m.Spec.FloatingIPAttachmentID != "fa" {
		t.Fatalf("expected backfill of attachment, got changed=%v err=%v spec=%q", changed, err, m.Spec.FloatingIPAttachmentID)
	}
}

func TestResourceRefsMachineConflicts(t *testing.T) {
	m := &infrav1.WXOneMachine{}
	m.Spec.ProviderID = ptr.To("wxone://abc")
	m.Status.Instance.ResourceID = "other"
	if _, err := syncMachineResourceRefs(m); err == nil {
		t.Fatal("expected an error when providerID and status instance differ")
	}

	m = &infrav1.WXOneMachine{}
	m.Spec.FloatingIPAttachmentID = "a"
	m.Status.FloatingIPAttachement.ResourceID = "b"
	if _, err := syncMachineResourceRefs(m); err == nil {
		t.Fatal("expected an error when attachment refs differ")
	}

	m = &infrav1.WXOneMachine{}
	m.Spec.ProviderID = ptr.To("aws://abc")
	if _, err := syncMachineResourceRefs(m); err == nil {
		t.Fatal("expected an error on a foreign providerID")
	}
}
