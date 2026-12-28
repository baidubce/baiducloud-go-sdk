package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListDiagnosisReportsResponse struct {
	bce.BaseResponse
	OrderBy          *string              `json:"orderBy,omitempty"`
	Order            *string              `json:"order,omitempty"`
	PageNo           *int32               `json:"pageNo,omitempty"`
	PageSize         *int32               `json:"pageSize,omitempty"`
	TotalCount       *int32               `json:"totalCount,omitempty"`
	ResultFilter     *string              `json:"resultFilter,omitempty"`
	DiagnosisReports []*DiagnosisTaskInfo `json:"diagnosisReports,omitempty"`
}
