package waf

import "github.com/baidubce/baiducloud-go-sdk/bce"

type InstanceListResponse struct {
	bce.BaseResponse
	Result  *interface{} `json:"result,omitempty"`
	Success *bool        `json:"success,omitempty"`
}
