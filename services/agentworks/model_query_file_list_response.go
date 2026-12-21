package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryFileListResponse struct {
	bce.BaseResponse
	Total *int64           `json:"total,omitempty"`
	Size  *int32           `json:"size,omitempty"`
	List  []*FileBriefResp `json:"list,omitempty"`
}
