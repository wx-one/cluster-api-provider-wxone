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
	"fmt"
	"strings"

	infrav1 "github.com/wx-one/cluster-api-provider-wxone/api/v1beta1"
)

const providerIDPrefix = "wxone://"

// syncRef keeps a spec ref and its status counterpart in sync.
// spec -> status restores a lost status (e.g. after clusterctl move),
// status -> spec backfills objects created before the spec refs existed.
// If both are set and differ, an error is returned and nothing is changed.
func syncRef(name string, spec, status *string) (bool, error) {
	switch {
	case *spec == *status:
		return false, nil
	case *status == "":
		*status = *spec
		return true, nil
	case *spec == "":
		*spec = *status
		return true, nil
	default:
		return false, fmt.Errorf("%s: spec ref %q and status %q differ, refusing to reconcile", name, *spec, *status)
	}
}

// syncClusterResourceRefs syncs spec.resourceRefs and status of a WXOneCluster in both directions.
// It returns true if the object was changed and needs to be patched.
func syncClusterResourceRefs(c *infrav1.WXOneCluster) (bool, error) {
	if c.Spec.ResourceRefs == nil {
		c.Spec.ResourceRefs = &infrav1.WXOneClusterResourceRefs{}
	}
	refs := c.Spec.ResourceRefs

	pairs := []struct {
		name   string
		spec   *string
		status *string
	}{
		{"project", &refs.ProjectID, &c.Status.Project.ResourceID},
		{"network", &refs.NetworkID, &c.Status.Network.ResourceID},
		{"subnet", &refs.SubnetID, &c.Status.Network.SubnetReference.ResourceID},
		{"floatingIP", &refs.FloatingIPID, &c.Status.FloatingIP.ResourceID},
		{"floatingIP address", &refs.FloatingIP, &c.Status.FloatingIP.IP},
		{"sshKey", &refs.SSHKeyID, &c.Status.SSHKey.ResourceID},
	}

	// validate all pairs first so that a conflict changes nothing
	for _, p := range pairs {
		if *p.spec != "" && *p.status != "" && *p.spec != *p.status {
			return false, fmt.Errorf("%s: spec ref %q and status %q differ, refusing to reconcile", p.name, *p.spec, *p.status)
		}
	}

	changed := false
	for _, p := range pairs {
		c, err := syncRef(p.name, p.spec, p.status)
		if err != nil {
			return false, err
		}
		changed = changed || c
	}

	if *refs == (infrav1.WXOneClusterResourceRefs{}) {
		c.Spec.ResourceRefs = nil
	}

	return changed, nil
}

// instanceIDFromProviderID extracts the instance ID from a providerID of the form wxone://<id>.
func instanceIDFromProviderID(providerID string) (string, error) {
	if !strings.HasPrefix(providerID, providerIDPrefix) {
		return "", fmt.Errorf("providerID %q does not start with %q", providerID, providerIDPrefix)
	}
	id := strings.TrimPrefix(providerID, providerIDPrefix)
	if id == "" {
		return "", fmt.Errorf("providerID %q contains no instance ID", providerID)
	}
	return id, nil
}

// syncMachineResourceRefs restores the instance and floating IP attachment of a WXOneMachine
// from its spec (providerID, floatingIPAttachmentID) and backfills the spec from the status.
// It returns true if the object was changed and needs to be patched.
func syncMachineResourceRefs(m *infrav1.WXOneMachine) (bool, error) {
	changed := false

	if m.Spec.ProviderID != nil && *m.Spec.ProviderID != "" {
		id, err := instanceIDFromProviderID(*m.Spec.ProviderID)
		if err != nil {
			return false, err
		}
		switch m.Status.Instance.ResourceID {
		case "":
			m.Status.Instance.ResourceID = id
			changed = true
		case id:
		default:
			return false, fmt.Errorf("instance: providerID %q and status %q differ, refusing to reconcile", *m.Spec.ProviderID, m.Status.Instance.ResourceID)
		}
	}

	if m.Spec.FloatingIPAttachmentID != "" && m.Status.FloatingIPAttachement.ResourceID != "" &&
		m.Spec.FloatingIPAttachmentID != m.Status.FloatingIPAttachement.ResourceID {
		return false, fmt.Errorf("floatingIPAttachment: spec ref %q and status %q differ, refusing to reconcile",
			m.Spec.FloatingIPAttachmentID, m.Status.FloatingIPAttachement.ResourceID)
	}
	c, err := syncRef("floatingIPAttachment", &m.Spec.FloatingIPAttachmentID, &m.Status.FloatingIPAttachement.ResourceID)
	if err != nil {
		return false, err
	}

	return changed || c, nil
}
