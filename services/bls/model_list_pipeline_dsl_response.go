package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListPipelineDSLResponse struct {
	bce.BaseResponse
	Success   *bool           `json:"success,omitempty"`
	Code      *string         `json:"code,omitempty"`
	Total     *int32          `json:"total,omitempty"`
	Functions []*FunctionDesc `json:"functions,omitempty"`
}
