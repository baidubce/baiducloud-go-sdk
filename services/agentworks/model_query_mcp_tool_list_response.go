package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryMcpToolListResponse struct {
	bce.BaseResponse
	Source *string    `json:"source,omitempty"`
	Tools  []*ToolDef `json:"tools,omitempty"`
}
