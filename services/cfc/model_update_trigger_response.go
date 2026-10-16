package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type UpdateTriggerResponse struct {
	bce.BaseResponse
	Relation *Relation `json:"Relation,omitempty"`
}
