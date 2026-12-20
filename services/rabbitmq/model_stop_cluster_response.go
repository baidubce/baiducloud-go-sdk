package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type StopClusterResponse struct {
	bce.BaseResponse
	ClusterId *string `json:"clusterId,omitempty"`
	ActionId  *string `json:"actionId,omitempty"`
}
