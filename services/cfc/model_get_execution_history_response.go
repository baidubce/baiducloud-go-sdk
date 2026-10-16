package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetExecutionHistoryResponse struct {
	bce.BaseResponse
	Events        []*ExecutionHistoryEvent `json:"events,omitempty"`
	ExecutionName *string                  `json:"executionName,omitempty"`
}

type ExecutionHistoryEvent struct {
	CostTime    *int64  `json:"costTime,omitempty"`
	EventDetail *string `json:"eventDetail,omitempty"`
	EventId     *string `json:"eventId,omitempty"`
	ExecutionId *string `json:"executionId,omitempty"`
	StateName   *string `json:"stateName,omitempty"`
	Time        *int64  `json:"time,omitempty"`
	Type        *string `json:"type,omitempty"`
}
