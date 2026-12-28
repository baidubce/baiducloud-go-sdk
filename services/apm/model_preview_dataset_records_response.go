package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type PreviewDatasetRecordsResponse struct {
	bce.BaseResponse
	Success   *bool            `json:"success,omitempty"`
	Code      *string          `json:"code,omitempty"`
	Message   *string          `json:"message,omitempty"`
	RequestId *string          `json:"requestId,omitempty"`
	Records   []*DatasetRecord `json:"records,omitempty"`
}
