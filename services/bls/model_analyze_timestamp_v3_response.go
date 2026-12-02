package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type AnalyzeTimestampV3Response struct {
	bce.BaseResponse
	Success *bool                 `json:"success,omitempty"`
	Code    *string               `json:"code,omitempty"`
	Result  *ParseTimestampResult `json:"result,omitempty"`
}
