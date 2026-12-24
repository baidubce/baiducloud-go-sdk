package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServiceStatusResponse struct {
	bce.BaseResponse
	Service   *map[string]*ServiceBriefStat `json:"service,omitempty"`
	RequestId *string                       `json:"requestId,omitempty"`
}
