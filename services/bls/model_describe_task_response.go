package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeTaskResponse struct {
	bce.BaseResponse
	Task *TaskDetail `json:"task,omitempty"`
}
