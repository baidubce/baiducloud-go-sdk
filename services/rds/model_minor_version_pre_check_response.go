package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type MinorVersionPreCheckResponse struct {
	bce.BaseResponse
	Result *bool `json:"result,omitempty"`
}
