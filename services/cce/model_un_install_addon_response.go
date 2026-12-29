package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UnInstallAddonResponse struct {
	bce.BaseResponse
	RequestID *string `json:"requestID,omitempty"`
	Code      *string `json:"code,omitempty"`
	Message   *string `json:"message,omitempty"`
}
