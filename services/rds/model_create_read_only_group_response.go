package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateReadOnlyGroupResponse struct {
	bce.BaseResponse
	RoGroupId         *string `json:"roGroupId,omitempty"`
	Status            *string `json:"status,omitempty"`
	RoGroupName       *string `json:"roGroupName,omitempty"`
	SourceAppId       *string `json:"sourceAppId,omitempty"`
	AppAmount         *int32  `json:"appAmount,omitempty"`
	VpcId             *string `json:"vpcId,omitempty"`
	SubnetId          *string `json:"subnetId,omitempty"`
	EnableDelayOff    *bool   `json:"enableDelayOff,omitempty"`
	DelayThreshold    *int32  `json:"delayThreshold,omitempty"`
	LeastAppAmount    *int32  `json:"leastAppAmount,omitempty"`
	BalanceReload     *bool   `json:"balanceReload,omitempty"`
	BgwGroupExclusive *bool   `json:"bgwGroupExclusive,omitempty"`
	BgwGroupId        *string `json:"bgwGroupId,omitempty"`
	Endpoint          *Dict   `json:"endpoint,omitempty"`
}
