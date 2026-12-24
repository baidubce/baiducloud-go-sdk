package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteGroupServiceResponse struct {
	bce.BaseResponse
	RequestId *string `json:"requestId,omitempty"`
}
