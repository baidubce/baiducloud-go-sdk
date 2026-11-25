package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type InstanceGroupDetailsResponse struct {
	bce.BaseResponse
	Group *Group `json:"group,omitempty"`
}
