package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetReportListResponse struct {
	bce.BaseResponse
	OrderBy        *string               `json:"orderBy,omitempty"`
	Order          *string               `json:"order,omitempty"`
	PageNo         *int32                `json:"pageNo,omitempty"`
	PageSize       *int32                `json:"pageSize,omitempty"`
	TotalCount     *int32                `json:"totalCount,omitempty"`
	ReportAbstract []*InspectionTaskInfo `json:"reportAbstract,omitempty"`
}
