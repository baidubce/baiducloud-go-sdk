package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeExecutionResponse struct {
	bce.BaseResponse
	Input          *string `json:"input,omitempty"`
	Output         *string `json:"output,omitempty"`
	StartedTime    *int32  `json:"startedTime,omitempty"`
	StoppedTime    *int32  `json:"stoppedTime,omitempty"`
	FlowName       *string `json:"flowName,omitempty"`
	Name           *string `json:"name,omitempty"`
	Status         *string `json:"status,omitempty"`
	FlowDefinition *string `json:"flowDefinition,omitempty"`
}
