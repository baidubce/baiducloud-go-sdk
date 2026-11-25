package rds

type RoGroup struct {
	RoGroupId         *string       `json:"roGroupId,omitempty"`
	RoGroupName       *string       `json:"roGroupName,omitempty"`
	RoGroupEndpoint   *InstanceDict `json:"roGroupEndpoint,omitempty"`
	VpcId             *string       `json:"vpcId,omitempty"`
	SubnetId          *string       `json:"subnetId,omitempty"`
	EipStatus         *string       `json:"eipStatus,omitempty"`
	RoGroupAppList    []*AppList    `json:"roGroupAppList,omitempty"`
	SimpleVpcVo       *SimpleVpcVo  `json:"SimpleVpcVo,omitempty"`
	SubnetVo          *SubnetVo     `json:"subnetVo,omitempty"`
	VpcVo             *SimpleVpcVo  `json:"vpcVo,omitempty"`
	Status            *string       `json:"status,omitempty"`
	Endpoint          *Dict         `json:"endpoint,omitempty"`
	SourceAppId       *string       `json:"sourceAppId,omitempty"`
	InstanceShortId   *string       `json:"instanceShortId,omitempty"`
	AppAmount         *int32        `json:"appAmount,omitempty"`
	AppList           []*AppList    `json:"appList,omitempty"`
	EnableDelayOff    *bool         `json:"enableDelayOff,omitempty"`
	DelayThreshold    *int32        `json:"delayThreshold,omitempty"`
	LeastAppAmount    *int32        `json:"leastAppAmount,omitempty"`
	BalanceReload     *bool         `json:"balanceReload,omitempty"`
	BgwGroupExclusive *bool         `json:"bgwGroupExclusive,omitempty"`
	BgwGroupId        *string       `json:"bgwGroupId,omitempty"`
	Region            *string       `json:"region,omitempty"`
}
