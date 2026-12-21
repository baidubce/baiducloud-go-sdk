package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QuerySessionListResponse struct {
	bce.BaseResponse
	Total *int64              `json:"total,omitempty"`
	Size  *int32              `json:"size,omitempty"`
	List  []*SessionBriefResp `json:"list,omitempty"`
}
