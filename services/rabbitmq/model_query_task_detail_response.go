package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTaskDetailResponse struct {
	bce.BaseResponse
	Action *interface{} `json:"action,omitempty"`
}
