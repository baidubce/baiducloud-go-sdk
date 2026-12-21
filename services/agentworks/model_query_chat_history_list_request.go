package agentworks

type QueryChatHistoryListRequest struct {
	SessionId *string   `json:"sessionId,omitempty"`
	Marker    *string   `json:"marker,omitempty"`
	MaxKeys   *int32    `json:"maxKeys,omitempty"`
	Order     *string   `json:"order,omitempty"`
	Kinds     []*string `json:"kinds,omitempty"`
}
