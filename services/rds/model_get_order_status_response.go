package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetOrderStatusResponse struct {
	bce.BaseResponse
	Status *string `json:"status,omitempty"`
}
