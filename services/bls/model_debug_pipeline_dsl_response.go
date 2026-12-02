package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DebugPipelineDSLResponse struct {
	bce.BaseResponse
	Success *bool           `json:"success,omitempty"`
	Code    *string         `json:"code,omitempty"`
	Result  *DebugDSLResult `json:"result,omitempty"`
}
