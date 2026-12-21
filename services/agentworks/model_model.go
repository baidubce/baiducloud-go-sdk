package agentworks

type Model struct {
	ModelId *string      `json:"modelId,omitempty"`
	Params  *ModelParams `json:"params,omitempty"`
}
