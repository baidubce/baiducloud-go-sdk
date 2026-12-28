package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeAnnotationQueueAnnotatorsResponse struct {
	bce.BaseResponse
	Success    *bool         `json:"success,omitempty"`
	Code       *string       `json:"code,omitempty"`
	Message    *string       `json:"message,omitempty"`
	RequestId  *string       `json:"requestId,omitempty"`
	Annotators []*Annotators `json:"annotators,omitempty"`
}
