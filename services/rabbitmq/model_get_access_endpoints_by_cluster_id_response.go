package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetAccessEndpointsByClusterIdResponse struct {
	bce.BaseResponse
	AccessEndpoints []*interface{} `json:"accessEndpoints,omitempty"`
}
