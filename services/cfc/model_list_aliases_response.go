package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListAliasesResponse struct {
	bce.BaseResponse
	Aliases    []*AliasConfiguration `json:"Aliases,omitempty"`
	NextMarker *string               `json:"NextMarker,omitempty"`
}
