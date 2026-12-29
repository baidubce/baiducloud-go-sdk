package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateClusterDeleteProtecResponse struct {
	bce.BaseResponse
	Success      *bool `json:"success,omitempty"`
	ForbidDelete *bool `json:"forbidDelete,omitempty"`
}
