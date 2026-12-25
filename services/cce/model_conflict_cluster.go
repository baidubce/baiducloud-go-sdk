package cce

type ConflictCluster struct {
	ClusterID     *string `json:"clusterID,omitempty"`
	ContainerCIDR *string `json:"containerCIDR,omitempty"`
}
