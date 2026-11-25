package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type JoinAnInstanceGroupResponse struct {
	bce.BaseResponse
	Result *int32 `json:"result,omitempty"`
}
