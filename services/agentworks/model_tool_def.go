package agentworks

type ToolDef struct {
	Name        *string                 `json:"name,omitempty"`
	Description *string                 `json:"description,omitempty"`
	InputSchema *map[string]interface{} `json:"inputSchema,omitempty"`
}
