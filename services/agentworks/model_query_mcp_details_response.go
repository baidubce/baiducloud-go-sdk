package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryMcpDetailsResponse struct {
	bce.BaseResponse
	McpId         *string        `json:"mcpId,omitempty"`
	Name          *string        `json:"name,omitempty"`
	Description   *string        `json:"description,omitempty"`
	ServerType    *string        `json:"serverType,omitempty"`
	Transport     *string        `json:"transport,omitempty"`
	Enabled       *bool          `json:"enabled,omitempty"`
	Version       *int64         `json:"version,omitempty"`
	Endpoint      *string        `json:"endpoint,omitempty"`
	BoundAgentNum *int64         `json:"boundAgentNum,omitempty"`
	CreateTime    *string        `json:"createTime,omitempty"`
	UpdateTime    *string        `json:"updateTime,omitempty"`
	Remote        *McpRemoteResp `json:"remote,omitempty"`
	Local         *McpLocalResp  `json:"local,omitempty"`
}
