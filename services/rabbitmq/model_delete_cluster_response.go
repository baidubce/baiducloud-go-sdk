package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteClusterResponse struct {
	bce.BaseResponse
	ClusterId *string `json:"clusterId,omitempty"`
}
