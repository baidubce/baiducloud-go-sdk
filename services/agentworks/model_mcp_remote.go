package agentworks

type McpRemote struct {
	Transport *string     `json:"transport,omitempty"`
	Url       *string     `json:"url,omitempty"`
	Headers   []*KeyValue `json:"headers,omitempty"`
}
