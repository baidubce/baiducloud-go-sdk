package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServicePodsResponse struct {
	bce.BaseResponse
	RequestId *string    `json:"requestId,omitempty"`
	Pods      []*InsInfo `json:"pods,omitempty"`
}
