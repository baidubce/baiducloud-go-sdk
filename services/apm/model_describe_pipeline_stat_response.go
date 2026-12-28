package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribePipelineStatResponse struct {
	bce.BaseResponse
	Success          *bool   `json:"success,omitempty"`
	Code             *string `json:"code,omitempty"`
	Message          *string `json:"message,omitempty"`
	RequestId        *string `json:"requestId,omitempty"`
	TotalInputRows   *int64  `json:"totalInputRows,omitempty"`
	TotalOutputRows  *int64  `json:"totalOutputRows,omitempty"`
	TotalOutputBytes *int64  `json:"totalOutputBytes,omitempty"`
	AvgDurationMs    *int64  `json:"avgDurationMs,omitempty"`
}
