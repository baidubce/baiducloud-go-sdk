package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryAgentListResponse struct {
	bce.BaseResponse
	Total *int64          `json:"total,omitempty"`
	Size  *int32          `json:"size,omitempty"`
	List  []*DefBriefResp `json:"list,omitempty"`
}
