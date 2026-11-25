package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ForceSwitchingOfHotActiveInstanceGroupsResponse struct {
	bce.BaseResponse
	BehindMaster *int32 `json:"behindMaster,omitempty"`
}
