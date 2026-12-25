package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type RecommendClusterIPCIDRResponse struct {
	bce.BaseResponse
	ErrMsg                        *string   `json:"errMsg,omitempty"`
	IsSuccess                     *bool     `json:"isSuccess,omitempty"`
	RecommendedClusterIPCIDRs     []*string `json:"recommendedClusterIPCIDRs,omitempty"`
	RecommendedClusterIPCIDRIPv6s []*string `json:"recommendedClusterIPCIDRIPv6s,omitempty"`
	RequestID                     *string   `json:"requestID,omitempty"`
}
