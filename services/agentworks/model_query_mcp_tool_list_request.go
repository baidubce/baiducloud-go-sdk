package agentworks

type QueryMcpToolListRequest struct {
	McpId  *string    `json:"mcpId,omitempty"`
	Remote *McpRemote `json:"remote,omitempty"`
}
