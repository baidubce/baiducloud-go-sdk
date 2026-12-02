package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeLogReduceResultResponse struct {
	bce.BaseResponse
	Success *bool                    `json:"success,omitempty"`
	Code    *string                  `json:"code,omitempty"`
	Message *string                  `json:"message,omitempty"`
	Result  *DescribeLogReduceResult `json:"result,omitempty"`
}
