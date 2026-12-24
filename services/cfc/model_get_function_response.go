package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetFunctionResponse struct {
	bce.BaseResponse
	Code          *CodeStorage           `json:"Code,omitempty"`
	Configuration *FunctionConfiguration `json:"Configuration,omitempty"`
	Concurrency   *map[string]int32      `json:"Concurrency,omitempty"`
}
