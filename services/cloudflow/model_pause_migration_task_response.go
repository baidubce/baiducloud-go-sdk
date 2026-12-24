package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type PauseMigrationTaskResponse struct {
	bce.BaseResponse
	Success *bool `json:"success,omitempty"`
}
