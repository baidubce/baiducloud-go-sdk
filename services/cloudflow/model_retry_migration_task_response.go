package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type RetryMigrationTaskResponse struct {
	bce.BaseResponse
	Success *bool `json:"success,omitempty"`
}
