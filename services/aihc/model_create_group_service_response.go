package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateGroupServiceResponse struct {
	bce.BaseResponse
	RequestId      *string `json:"requestId,omitempty"`
	ServiceGroupId *string `json:"serviceGroupId,omitempty"`
}
