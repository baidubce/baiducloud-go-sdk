package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeLLMUsersResponse struct {
	bce.BaseResponse
	Success   *bool      `json:"success,omitempty"`
	Code      *string    `json:"code,omitempty"`
	Message   *string    `json:"message,omitempty"`
	RequestId *string    `json:"requestId,omitempty"`
	Total     *int32     `json:"total,omitempty"`
	Users     []*LLMUser `json:"users,omitempty"`
}
