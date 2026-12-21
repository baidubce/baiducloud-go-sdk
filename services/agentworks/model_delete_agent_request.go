package agentworks

type DeleteAgentRequest struct {
	AgentName *string `json:"agentName,omitempty"`
	AgentId   *string `json:"agentId,omitempty"`
}
