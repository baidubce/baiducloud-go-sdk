package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteMigrationTaskResponse struct {
	bce.BaseResponse
	Success *bool `json:"success,omitempty"`
}
