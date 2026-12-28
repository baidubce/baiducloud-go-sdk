package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type BatchCreateDiagnosisTasksResponse struct {
	bce.BaseResponse
	TaskIds []*string `json:"taskIds,omitempty"`
}
