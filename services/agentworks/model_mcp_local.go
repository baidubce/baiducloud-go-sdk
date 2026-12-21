package agentworks

type McpLocal struct {
	Command *string     `json:"command,omitempty"`
	Args    []*string   `json:"args,omitempty"`
	Env     []*KeyValue `json:"env,omitempty"`
}
