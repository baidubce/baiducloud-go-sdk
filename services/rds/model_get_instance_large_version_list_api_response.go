package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetInstanceLargeVersionListApiResponse struct {
	bce.BaseResponse
	RdsMajorVersionList []*MajorVersion `json:"rdsMajorVersionList,omitempty"`
}
