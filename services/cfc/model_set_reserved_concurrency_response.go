package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type SetReservedConcurrencyResponse struct {
	bce.BaseResponse
	ReservedConcurrentExecutions *int32 `json:"ReservedConcurrentExecutions,omitempty"`
}
