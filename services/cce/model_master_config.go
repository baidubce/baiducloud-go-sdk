package cce

type MasterConfig struct {
	MasterType                 *string      `json:"masterType,omitempty"`
	ClusterHA                  *int32       `json:"clusterHA,omitempty"`
	ClusterBLBVPCSubnetID      *string      `json:"clusterBLBVPCSubnetID,omitempty"`
	ManagedClusterMasterOption *interface{} `json:"managedClusterMasterOption,omitempty"`
	ExposedPublic              *bool        `json:"exposedPublic,omitempty"`
}
