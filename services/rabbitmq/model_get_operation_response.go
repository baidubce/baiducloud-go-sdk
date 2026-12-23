package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetOperationResponse struct {
	bce.BaseResponse
	Operation *OperationDetail `json:"operation,omitempty"`
}
