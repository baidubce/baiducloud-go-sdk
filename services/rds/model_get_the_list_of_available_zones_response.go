package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetTheListOfAvailableZonesResponse struct {
	bce.BaseResponse
	Zones []*ZoneNames `json:"zones,omitempty"`
}
