package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListClustersResponse struct {
	bce.BaseResponse
	ClusterPage *ClusterPage `json:"clusterPage,omitempty"`
	RequestID   *string      `json:"requestID,omitempty"`
}
