package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ViewInstanceUpgradableMinorVersionsResponse struct {
	bce.BaseResponse
	RdsMinorVersionList []*RdsMinorVersionList `json:"rdsMinorVersionList,omitempty"`
}
