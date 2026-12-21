package agentworks

type Spec struct {
	HarnessType    *string               `json:"harnessType,omitempty"`
	HarnessVersion *string               `json:"harnessVersion,omitempty"`
	Model          *Model                `json:"model,omitempty"`
	SystemPrompt   *string               `json:"systemPrompt,omitempty"`
	Skills         []*string             `json:"skills,omitempty"`
	SetupScript    *string               `json:"setupScript,omitempty"`
	Capabilities   []*string             `json:"capabilities,omitempty"`
	Limits         *Limits               `json:"limits,omitempty"`
	Network        *Network              `json:"network,omitempty"`
	MemorySpaces   []*MemorySpaceBinding `json:"memorySpaces,omitempty"`
	McpServers     []*string             `json:"mcpServers,omitempty"`
	HarnessConfig  *HarnessConfig        `json:"harnessConfig,omitempty"`
}
