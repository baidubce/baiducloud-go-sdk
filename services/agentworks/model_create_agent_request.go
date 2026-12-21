package agentworks

type CreateAgentRequest struct {
	Metadata *Metadata `json:"metadata,omitempty"`
	Spec     *Spec     `json:"spec,omitempty"`
}
