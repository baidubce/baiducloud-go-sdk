package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListExecutionsResponse struct {
	bce.BaseResponse
	Executions []*interface{} `json:"executions,omitempty"`
	Total      *int64         `json:"total,omitempty"`
}
