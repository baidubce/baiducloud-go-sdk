package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListEventSourceMappingsResponse struct {
	bce.BaseResponse
	EventSourceMappings []*EventSourceMapping `json:"EventSourceMappings,omitempty"`
	NextMarker          *string               `json:"NextMarker,omitempty"`
}
