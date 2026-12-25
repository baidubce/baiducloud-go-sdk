package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type RecommendContainerCIDRResponse struct {
	bce.BaseResponse
	ErrMsg                        *string   `json:"errMsg,omitempty"`
	IsSuccess                     *bool     `json:"isSuccess,omitempty"`
	RecommendedContainerCIDRs     []*string `json:"recommendedContainerCIDRs,omitempty"`
	RecommendedContainerCIDRIPv6s []*string `json:"recommendedContainerCIDRIPv6s,omitempty"`
	RequestID                     *string   `json:"requestID,omitempty"`
}
