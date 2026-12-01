// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package executor

import (
	"fmt"
	"strings"

	"github.com/gardener/machine-controller-manager-provider-openstack/pkg/apis/cloudprovider"
)

// encodeProviderID encodes the ID of a server.
func encodeProviderID(region string, machineID string) string {
	return fmt.Sprintf("openstack:///%s/%s", region, machineID)
}

// DecodeProviderID decodes a provider-encoded ID into the ID of the server.
func DecodeProviderID(id string) string {
	splitProviderID := strings.Split(id, "/")
	return splitProviderID[len(splitProviderID)-1]
}

func strSliceContains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

func isEmptyString(ptr *string) bool {
	if ptr == nil {
		return true
	}

	if len(strings.TrimSpace(*ptr)) == 0 {
		return true
	}

	return false
}

// findMandatoryTags extracts the unique cluster and node-role tag keys from tags.
// It returns an error if either key is absent or if more than one key shares the same prefix,
// which would make server-list filtering (done by callers) ambiguous.
func findMandatoryTags(tags map[string]string) (string, string, error) {
	var (
		searchClusterName = ""
		searchNodeRole    = ""
		clusterTagCount   = 0
		nodeRoleTagCount  = 0
	)

	for key := range tags {
		if strings.HasPrefix(key, cloudprovider.ServerTagClusterPrefix) {
			searchClusterName = key
			clusterTagCount++
		} else if strings.HasPrefix(key, cloudprovider.ServerTagRolePrefix) {
			searchNodeRole = key
			nodeRoleTagCount++
		}
	}

	if clusterTagCount > 1 {
		return "", "", fmt.Errorf("operation can not proceed: multiple cluster tags found")
	}
	if nodeRoleTagCount > 1 {
		return "", "", fmt.Errorf("operation can not proceed: multiple node role tags found")
	}
	if searchClusterName == "" || searchNodeRole == "" {
		return "", "", fmt.Errorf("operation can not proceed: cluster/role tags are missing")
	}
	return searchClusterName, searchNodeRole, nil
}
