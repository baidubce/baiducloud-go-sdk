package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateTriggerResponse struct {
	bce.BaseResponse
	Relation *map[string]string `json:"Relation,omitempty"`
}
