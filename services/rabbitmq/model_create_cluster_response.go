package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateClusterResponse struct {
	bce.BaseResponse
	ClusterId *string `json:"clusterId,omitempty"`
}
