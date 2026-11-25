package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type PreCheckApiForMajorVersionUpgradeResponse struct {
	bce.BaseResponse
	TdeStatus *string `json:"tdeStatus,omitempty"`
	Sysdb     *string `json:"sysdb,omitempty"`
	Gtid      *string `json:"gtid,omitempty"`
	Noninnodb *string `json:"noninnodb,omitempty"`
	Fts       *string `json:"fts,omitempty"`
	Event     *string `json:"event,omitempty"`
	Trigger   *string `json:"trigger,omitempty"`
}
