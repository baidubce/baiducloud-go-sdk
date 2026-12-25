package cce

type CheckAuxiliaryIPCIDRRequest struct {
	IpVersion         *string `json:"ipVersion,omitempty"`
	ContainerCIDR     *string `json:"containerCIDR,omitempty"`
	ContainerCIDRIPv6 *string `json:"containerCIDRIPv6,omitempty"`
	VpcID             *string `json:"vpcID,omitempty"`
	VpcCIDR           *string `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6       *string `json:"vpcCIDRIPv6,omitempty"`
	IsEBPF            *bool   `json:"isEBPF,omitempty"`
}
