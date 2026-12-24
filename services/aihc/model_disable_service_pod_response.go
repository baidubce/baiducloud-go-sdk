package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DisableServicePodResponse struct {
	bce.BaseResponse
	RequestId *string `json:"requestId,omitempty"`
}
