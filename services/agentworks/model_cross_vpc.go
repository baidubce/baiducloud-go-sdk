package agentworks

type CrossVPC struct {
	VpcId           *string `json:"vpcId,omitempty"`
	SubnetId        *string `json:"subnetId,omitempty"`
	SecurityGroupId *string `json:"securityGroupId,omitempty"`
	RouteAllTraffic *bool   `json:"routeAllTraffic,omitempty"`
}
