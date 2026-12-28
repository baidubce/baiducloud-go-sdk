package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeLLMSessionTracesResponse struct {
	bce.BaseResponse
	Success     *bool                  `json:"success,omitempty"`
	Code        *string                `json:"code,omitempty"`
	Message     *string                `json:"message,omitempty"`
	RequestId   *string                `json:"requestId,omitempty"`
	Traces      []*LLMSessionTraceItem `json:"traces,omitempty"`
	IsTruncated *bool                  `json:"isTruncated,omitempty"`
	NextMarker  *string                `json:"nextMarker,omitempty"`
}
