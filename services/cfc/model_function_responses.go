package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateFunctionResponse struct {
	bce.BaseResponse
	FunctionConfiguration
}

type GetFunctionResponse struct {
	bce.BaseResponse
	Code          *CodeStorage           `json:"Code,omitempty"`
	Configuration *FunctionConfiguration `json:"Configuration,omitempty"`
}

type GetFunctionConfigurationResponse struct {
	bce.BaseResponse
	FunctionConfiguration
}

type UpdateFunctionCodeResponse struct {
	bce.BaseResponse
	FunctionConfiguration
}

type UpdateFunctionConfigResponse struct {
	bce.BaseResponse
	FunctionConfiguration
}
