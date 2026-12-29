package cce

type CreateAClusterV2Request struct {
	Cluster *ClusterSpec          `json:"cluster,omitempty"`
	Masters []*InstanceSet        `json:"masters,omitempty"`
	Nodes   []*InstanceSet        `json:"nodes,omitempty"`
	Options *CreateClusterOptions `json:"options,omitempty"`
}
