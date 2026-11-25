package rds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ExampleGroupListResponse struct {
	bce.BaseResponse
	Result []*GroupInfo `json:"result,omitempty"`
}
