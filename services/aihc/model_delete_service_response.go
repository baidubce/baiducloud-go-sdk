package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteServiceResponse struct {
	bce.BaseResponse
	RequestId *string `json:"requestId,omitempty"`
}
