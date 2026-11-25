package rds

type CreateReadOnlyGroupRequest struct {
	SourceAppId       *string `json:"-"`
	VpcId             *string `json:"vpcId,omitempty"`
	SubnetId          *string `json:"subnetId,omitempty"`
	RoGroupName       *string `json:"roGroupName,omitempty"`
	EnableDelayOff    *bool   `json:"enableDelayOff,omitempty"`
	LeastAppAmount    *int32  `json:"leastAppAmount,omitempty"`
	BalanceReload     *bool   `json:"balanceReload,omitempty"`
	BgwGroupExclusive *bool   `json:"bgwGroupExclusive,omitempty"`
	BgwGroupId        *string `json:"bgwGroupId,omitempty"`
	EntryPort         *int32  `json:"entryPort,omitempty"`
	VnetIp            *string `json:"vnetIp,omitempty"`
	DelayThreshold    *int32  `json:"delayThreshold,omitempty"`
}
