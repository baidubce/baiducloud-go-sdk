package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListFlowResponse struct {
	bce.BaseResponse
	Flows []*FlowListItem `json:"flows,omitempty"`
}
