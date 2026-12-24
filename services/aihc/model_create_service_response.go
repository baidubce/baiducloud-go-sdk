package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateServiceResponse struct {
	bce.BaseResponse
	RequestId *string `json:"requestId,omitempty"`
	ServiceId *string `json:"serviceId,omitempty"`
}
