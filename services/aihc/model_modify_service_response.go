package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ModifyServiceResponse struct {
	bce.BaseResponse
	ServiceId *string `json:"serviceId,omitempty"`
	RequestId *string `json:"requestId,omitempty"`
}
