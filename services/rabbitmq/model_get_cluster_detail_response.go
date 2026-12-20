package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetClusterDetailResponse struct {
	bce.BaseResponse
	Cluster *interface{} `json:"cluster,omitempty"`
}
