package agentworks

type QueryAgentDetailsRequest struct {
	AgentName *string `json:"agentName,omitempty"`
	AgentId   *string `json:"agentId,omitempty"`
}
