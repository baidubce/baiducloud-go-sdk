package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetReportConfigResponse struct {
	bce.BaseResponse
	ReporterTypeList []*ReporterTypeConfig `json:"reporterTypeList,omitempty"`
}
