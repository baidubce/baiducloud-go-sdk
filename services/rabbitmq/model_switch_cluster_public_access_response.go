package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type SwitchClusterPublicAccessResponse struct {
	bce.BaseResponse
	ClusterId *string `json:"clusterId,omitempty"`
	ActionId  *string `json:"actionId,omitempty"`
}
