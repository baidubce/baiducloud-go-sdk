package agentworks

type QueryASingleChatRecordRequest struct {
	SessionId *string `json:"sessionId,omitempty"`
	MessageId *string `json:"messageId,omitempty"`
}
