package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ParseSampleLogV3Response struct {
	bce.BaseResponse
	ProcessType *string      `json:"processType,omitempty"`
	FieldList   []*FieldInfo `json:"fieldList,omitempty"`
}
