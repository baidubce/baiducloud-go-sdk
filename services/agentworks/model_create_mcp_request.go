package agentworks

type CreateMcpRequest struct {
	Name        *string    `json:"name,omitempty"`
	Description *string    `json:"description,omitempty"`
	ServerType  *string    `json:"serverType,omitempty"`
	Enabled     *bool      `json:"enabled,omitempty"`
	Remote      *McpRemote `json:"remote,omitempty"`
	Local       *McpLocal  `json:"local,omitempty"`
}
