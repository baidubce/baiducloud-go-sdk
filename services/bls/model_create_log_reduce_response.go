package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateLogReduceResponse struct {
	bce.BaseResponse
	Success *bool                  `json:"success,omitempty"`
	Code    *string                `json:"code,omitempty"`
	Message *string                `json:"message,omitempty"`
	Result  *CreateLogReduceResult `json:"result,omitempty"`
}
