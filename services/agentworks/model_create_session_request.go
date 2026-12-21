package agentworks

type CreateSessionRequest struct {
	AgentName *string            `json:"agentName,omitempty"`
	EnvVars   *map[string]string `json:"envVars,omitempty"`
	FileIds   []*string          `json:"fileIds,omitempty"`
}
