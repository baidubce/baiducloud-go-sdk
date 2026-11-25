package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type InstanceGroupPreCheckInstanceConnectivityCheckResponse struct {
	bce.BaseResponse
	Result *bool `json:"result,omitempty"`
}
