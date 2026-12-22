package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetClusterAccessEndpointsResponse struct {
	bce.BaseResponse
	AccessEndpoints []*interface{} `json:"accessEndpoints,omitempty"`
}
