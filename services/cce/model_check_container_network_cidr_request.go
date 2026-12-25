package cce

type CheckContainerNetworkCIDRRequest struct {
	IpVersion         *string `json:"ipVersion,omitempty"`
	ClusterIPCIDR     *string `json:"clusterIPCIDR,omitempty"`
	ClusterIPCIDRIPv6 *string `json:"clusterIPCIDRIPv6,omitempty"`
	ContainerCIDR     *string `json:"containerCIDR,omitempty"`
	ContainerCIDRIPv6 *string `json:"containerCIDRIPv6,omitempty"`
	MaxPodsPerNode    *int32  `json:"maxPodsPerNode,omitempty"`
	VpcID             *string `json:"vpcID,omitempty"`
	VpcCIDR           *string `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6       *string `json:"vpcCIDRIPv6,omitempty"`
}
