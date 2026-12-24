package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetMigrationTaskResponse struct {
	bce.BaseResponse
	Success *bool       `json:"success,omitempty"`
	Result  []*TaskInfo `json:"result,omitempty"`
}
