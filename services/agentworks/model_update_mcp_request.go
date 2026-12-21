package agentworks

type UpdateMcpRequest struct {
	McpId       *string    `json:"mcpId,omitempty"`
	Version     *int64     `json:"version,omitempty"`
	Description *string    `json:"description,omitempty"`
	Enabled     *bool      `json:"enabled,omitempty"`
	Remote      *McpRemote `json:"remote,omitempty"`
	Local       *McpLocal  `json:"local,omitempty"`
}
