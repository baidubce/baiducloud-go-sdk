package agentworks

type SynchronizeMessageSendingRequest struct {
	SessionId *string            `json:"sessionId,omitempty"`
	Text      *string            `json:"text,omitempty"`
	EnvVars   *map[string]string `json:"envVars,omitempty"`
	FileIds   []*string          `json:"fileIds,omitempty"`
}
