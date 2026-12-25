package cce

type CheckClusterIPCIDRRequest struct {
	IpVersion         *string `json:"ipVersion,omitempty"`
	ClusterIPCIDR     *string `json:"clusterIPCIDR,omitempty"`
	ClusterIPCIDRIPv6 *string `json:"clusterIPCIDRIPv6,omitempty"`
	VpcID             *string `json:"vpcID,omitempty"`
	VpcCIDR           *string `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6       *string `json:"vpcCIDRIPv6,omitempty"`
}
