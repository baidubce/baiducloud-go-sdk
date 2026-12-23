package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetActionResponse struct {
	bce.BaseResponse
	Action *Action `json:"action,omitempty"`
}
