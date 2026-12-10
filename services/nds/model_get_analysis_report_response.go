package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetAnalysisReportResponse struct {
	bce.BaseResponse
	ReportId      *string `json:"reportId,omitempty"`
	PathId        *string `json:"pathId,omitempty"`
	Status        *string `json:"status,omitempty"`
	Reachability  *string `json:"reachability,omitempty"`
	ReportDetails []*Node `json:"reportDetails,omitempty"`
	PathDetails   *string `json:"pathDetails,omitempty"`
	CreateTime    *string `json:"createTime,omitempty"`
}
