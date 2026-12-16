package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type AddShardSetInstanceComponentResponse struct {
	bce.BaseResponse
	NodeId []*string `json:"nodeId,omitempty"`
}
