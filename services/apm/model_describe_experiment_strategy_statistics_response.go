package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeExperimentStrategyStatisticsResponse struct {
	bce.BaseResponse
	Success                   *bool    `json:"success,omitempty"`
	Code                      *string  `json:"code,omitempty"`
	Message                   *string  `json:"message,omitempty"`
	RequestId                 *string  `json:"requestId,omitempty"`
	ExperimentRunSuccessCount *int32   `json:"experimentRunSuccessCount,omitempty"`
	ExperimentRunFailedCount  *int32   `json:"experimentRunFailedCount,omitempty"`
	ExperimentRunAvgLantency  *float64 `json:"experimentRunAvgLantency,omitempty"`
	TotalTokenCount           *int64   `json:"totalTokenCount,omitempty"`
}
