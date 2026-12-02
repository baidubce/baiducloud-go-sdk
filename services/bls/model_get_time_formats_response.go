package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetTimeFormatsResponse struct {
	bce.BaseResponse
	TimeFormats []*string `json:"timeFormats,omitempty"`
}
