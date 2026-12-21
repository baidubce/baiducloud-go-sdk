package agentworks

type McpLocalResp struct {
	Command *string      `json:"command,omitempty"`
	Args    []*string    `json:"args,omitempty"`
	Env     []*McpKVResp `json:"env,omitempty"`
}
