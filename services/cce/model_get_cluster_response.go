package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetClusterResponse struct {
	bce.BaseResponse
	Cluster   *Cluster `json:"cluster,omitempty"`
	RequestID *string  `json:"requestID,omitempty"`
}
