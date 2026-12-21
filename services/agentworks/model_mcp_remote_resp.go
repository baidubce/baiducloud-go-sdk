package agentworks

type McpRemoteResp struct {
	Url     *string      `json:"url,omitempty"`
	Headers []*McpKVResp `json:"headers,omitempty"`
}
