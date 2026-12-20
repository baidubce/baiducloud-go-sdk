package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetOperationsDetailResponse struct {
	bce.BaseResponse
	Operation *interface{} `json:"operation,omitempty"`
}
