package cce

type RecommendContainerCIDRRequest struct {
	ClusterMaxNodeNum   *int32    `json:"clusterMaxNodeNum,omitempty"`
	IpVersion           *string   `json:"ipVersion,omitempty"`
	K8sVersion          *string   `json:"k8sVersion,omitempty"`
	MaxPodsPerNode      *int32    `json:"maxPodsPerNode,omitempty"`
	PrivateNetCIDRs     []*string `json:"privateNetCIDRs,omitempty"`
	PrivateNetCIDRIPv6s []*string `json:"privateNetCIDRIPv6s,omitempty"`
	VpcID               *string   `json:"vpcID,omitempty"`
	VpcCIDR             *string   `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6         *string   `json:"vpcCIDRIPv6,omitempty"`
}
