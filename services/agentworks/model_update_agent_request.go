package agentworks

type UpdateAgentRequest struct {
	AgentId  *string   `json:"agentId,omitempty"`
	Metadata *Metadata `json:"metadata,omitempty"`
	Spec     *Spec     `json:"spec,omitempty"`
}
