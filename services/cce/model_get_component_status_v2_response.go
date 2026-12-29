package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetComponentStatusV2Response struct {
	bce.BaseResponse
	RequestID *string      `json:"requestID,omitempty"`
	Items     []*AddOnInfo `json:"items,omitempty"`
	Code      *string      `json:"code,omitempty"`
	Message   *string      `json:"message,omitempty"`
}
