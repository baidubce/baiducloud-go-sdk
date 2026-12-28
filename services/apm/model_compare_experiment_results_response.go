package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CompareExperimentResultsResponse struct {
	bce.BaseResponse
	Success        *bool                   `json:"success,omitempty"`
	Code           *string                 `json:"code,omitempty"`
	Message        *string                 `json:"message,omitempty"`
	RequestId      *string                 `json:"requestId,omitempty"`
	CompareResults []*ExperimentComparison `json:"compareResults,omitempty"`
	PageNo         *int32                  `json:"pageNo,omitempty"`
	PageSize       *int32                  `json:"pageSize,omitempty"`
	TotalCount     *int64                  `json:"totalCount,omitempty"`
}
