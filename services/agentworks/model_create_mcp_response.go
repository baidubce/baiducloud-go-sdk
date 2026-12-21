package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateMcpResponse struct {
	bce.BaseResponse
	McpId   *string `json:"mcpId,omitempty"`
	Name    *string `json:"name,omitempty"`
	Version *int64  `json:"version,omitempty"`
}
