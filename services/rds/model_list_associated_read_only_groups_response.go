package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListAssociatedReadOnlyGroupsResponse struct {
	bce.BaseResponse
	RoGroupList []*RoGroup `json:"roGroupList,omitempty"`
}
