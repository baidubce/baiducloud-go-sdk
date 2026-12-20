package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateClusterGetPriceResponse struct {
	bce.BaseResponse
	ClusterPrice *float64 `json:"clusterPrice,omitempty"`
}
