package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListVersionsByFunctionResponse struct {
	bce.BaseResponse
	Versions   []*FunctionConfiguration `json:"Versions,omitempty"`
	NextMarker *string                  `json:"NextMarker,omitempty"`
}
