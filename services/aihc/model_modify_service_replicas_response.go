package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ModifyServiceReplicasResponse struct {
	bce.BaseResponse
	RequestId *string `json:"requestId,omitempty"`
}
