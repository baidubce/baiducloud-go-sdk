package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateMigrationFromListResponse struct {
	bce.BaseResponse
	Success      *bool        `json:"success,omitempty"`
	Result       *interface{} `json:"result,omitempty"`
	ResultTaskID []*string    `json:"result.taskID,omitempty"`
}
