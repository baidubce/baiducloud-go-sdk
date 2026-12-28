package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateInspectionResponse struct {
	bce.BaseResponse
	TaskId *string `json:"taskId,omitempty"`
}
