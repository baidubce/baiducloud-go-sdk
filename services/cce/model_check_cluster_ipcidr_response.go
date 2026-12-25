package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CheckClusterIPCIDRResponse struct {
	bce.BaseResponse
	ErrMsg     *string `json:"errMsg,omitempty"`
	IsConflict *bool   `json:"isConflict,omitempty"`
	RequestID  *string `json:"requestID,omitempty"`
}
