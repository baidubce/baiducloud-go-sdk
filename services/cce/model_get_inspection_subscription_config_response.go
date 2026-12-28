package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetInspectionSubscriptionConfigResponse struct {
	bce.BaseResponse
	InspectionConfig   *InspectionConfig   `json:"inspectionConfig,omitempty"`
	SubscriptionConfig *SubscriptionConfig `json:"subscriptionConfig,omitempty"`
}
