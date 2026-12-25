package cce

type RecommendClusterIPCIDRRequest struct {
	ClusterMaxServiceNum *int32    `json:"clusterMaxServiceNum,omitempty"`
	IpVersion            *string   `json:"ipVersion,omitempty"`
	ContainerCIDR        *string   `json:"containerCIDR,omitempty"`
	ContainerCIDRIPv6    *string   `json:"containerCIDRIPv6,omitempty"`
	PrivateNetCIDRs      []*string `json:"privateNetCIDRs,omitempty"`
	PrivateNetCIDRIPv6s  []*string `json:"privateNetCIDRIPv6s,omitempty"`
	VpcID                *string   `json:"vpcID,omitempty"`
	VpcCIDR              *string   `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6          *string   `json:"vpcCIDRIPv6,omitempty"`
}
