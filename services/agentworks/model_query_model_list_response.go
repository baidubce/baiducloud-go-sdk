package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryModelListResponse struct {
	bce.BaseResponse
	Models []*ModelItem `json:"models,omitempty"`
	Total  *int64       `json:"total,omitempty"`
	Size   *int32       `json:"size,omitempty"`
}
