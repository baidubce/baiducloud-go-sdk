package waf

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CustomRuleListResponse struct {
	bce.BaseResponse
	Success *bool        `json:"success,omitempty"`
	Status  *int32       `json:"status,omitempty"`
	Result  *interface{} `json:"result,omitempty"`
}
