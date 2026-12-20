package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTaskDetailResponse struct {
	bce.BaseResponse
	Job *interface{} `json:"job,omitempty"`
}
