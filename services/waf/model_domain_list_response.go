package waf

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DomainListResponse struct {
	bce.BaseResponse
	Success *bool        `json:"success,omitempty"`
	Result  *interface{} `json:"result,omitempty"`
}
