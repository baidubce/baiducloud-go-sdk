package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListMigrationTasksSimpleResponse struct {
	bce.BaseResponse
	Success *bool             `json:"success,omitempty"`
	Result  []*TaskSimpleInfo `json:"result,omitempty"`
}
