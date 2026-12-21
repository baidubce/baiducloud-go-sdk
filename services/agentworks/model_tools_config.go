package agentworks

type ToolsConfig struct {
	Builtin []*string          `json:"builtin,omitempty"`
	Deny    []*string          `json:"deny,omitempty"`
	Bash    *map[string]string `json:"bash,omitempty"`
}
