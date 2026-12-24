package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetExecutionHistoryResponse struct {
	bce.BaseResponse
	Events        []*ExecutionHistoryEvent `json:"events,omitempty"`
	ExecutionName *string                  `json:"executionName,omitempty"`
}
