package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetReadOnlyNodeListResponse struct {
	bce.BaseResponse
	ReadOnlyList []*interface{} `json:"readOnlyList,omitempty"`
	CompId       *string        `json:"+compId,omitempty"`
	NodeIds      []*string      `json:"+nodeIds,omitempty"`
}
