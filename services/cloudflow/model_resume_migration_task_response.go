package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ResumeMigrationTaskResponse struct {
	bce.BaseResponse
	Success *bool `json:"success,omitempty"`
}
