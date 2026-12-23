package kms

import "github.com/baidubce/baiducloud-go-sdk/bce"

type EnableRotationResponse struct {
	bce.BaseResponse
	Success *int32 `json:"success,omitempty"`
}
