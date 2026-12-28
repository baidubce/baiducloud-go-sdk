package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeExperimentResultsResponse struct {
	bce.BaseResponse
	Success           *bool               `json:"success,omitempty"`
	Code              *string             `json:"code,omitempty"`
	Message           *string             `json:"message,omitempty"`
	RequestId         *string             `json:"requestId,omitempty"`
	ExperimentResults []*ExperimentResult `json:"experimentResults,omitempty"`
	NextMarker        *string             `json:"nextMarker,omitempty"`
	IsTruncated       *bool               `json:"isTruncated,omitempty"`
	TotalCount        *int64              `json:"totalCount,omitempty"`
}
