package agentworks

type QuerySessionListRequest struct {
	SessionId *string   `json:"sessionId,omitempty"`
	AgentId   *string   `json:"agentId,omitempty"`
	ActorId   *string   `json:"actorId,omitempty"`
	Status    []*string `json:"status,omitempty"`
	PageNo    *int32    `json:"pageNo,omitempty"`
	PageSize  *int32    `json:"pageSize,omitempty"`
}
