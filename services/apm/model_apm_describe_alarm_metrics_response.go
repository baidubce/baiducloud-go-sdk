package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ApmDescribeAlarmMetricsResponse struct {
	bce.BaseResponse
	Success       *bool               `json:"success,omitempty"`
	Code          *string             `json:"code,omitempty"`
	Message       *string             `json:"message,omitempty"`
	RequestId     *string             `json:"requestId,omitempty"`
	Metrics       []*AlarmEventMetric `json:"metrics,omitempty"`
	Filters       []*AlarmEventFilter `json:"filters,omitempty"`
	PeriodSeconds *int32              `json:"periodSeconds,omitempty"`
}
