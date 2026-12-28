package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeAgentMetricDataResponse struct {
	bce.BaseResponse
	Success    *bool              `json:"success,omitempty"`
	Code       *string            `json:"code,omitempty"`
	Message    *string            `json:"message,omitempty"`
	RequestId  *string            `json:"requestId,omitempty"`
	Timeseries []*AgentTimeSeries `json:"timeseries,omitempty"`
	Incomplete *bool              `json:"incomplete,omitempty"`
}
