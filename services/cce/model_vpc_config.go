package cce

type VPCConfig struct {
	VpcID             *string        `json:"vpcID,omitempty"`
	VpcSubnetID       *string        `json:"vpcSubnetID,omitempty"`
	SecurityGroupID   *string        `json:"securityGroupID,omitempty"`
	SecurityGroupType *string        `json:"securityGroupType,omitempty"`
	SecurityGroup     *SecurityGroup `json:"securityGroup,omitempty"`
	VpcSubnetType     *string        `json:"vpcSubnetType,omitempty"`
	VpcSubnetCIDR     *string        `json:"vpcSubnetCIDR,omitempty"`
	VpcSubnetCIDRIPv6 *string        `json:"vpcSubnetCIDRIPv6,omitempty"`
	AvailableZone     *string        `json:"availableZone,omitempty"`
	OptionalSubnetIDs []*string      `json:"optionalSubnetIDs,omitempty"`
}
