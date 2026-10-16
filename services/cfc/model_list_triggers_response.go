package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListTriggersResponse struct {
	bce.BaseResponse
	Relation []*Relation `json:"Relation,omitempty"`
}
