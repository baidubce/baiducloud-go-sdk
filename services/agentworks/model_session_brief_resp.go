package agentworks

type SessionBriefResp struct {
	SessionId       *string `json:"sessionId,omitempty"`
	Title           *string `json:"title,omitempty"`
	AgentId         *string `json:"agentId,omitempty"`
	ActorId         *string `json:"actorId,omitempty"`
	SessionType     *string `json:"sessionType,omitempty"`
	Status          *string `json:"status,omitempty"`
	EndReason       *string `json:"endReason,omitempty"`
	Ended           *bool   `json:"ended,omitempty"`
	SpecVersion     *int64  `json:"specVersion,omitempty"`
	HistoryStatus   *string `json:"historyStatus,omitempty"`
	CreateTime      *string `json:"createTime,omitempty"`
	LastActiveTime  *string `json:"lastActiveTime,omitempty"`
	ExpireTime      *string `json:"expireTime,omitempty"`
	HarnessType     *string `json:"harnessType,omitempty"`
	SandboxPlatform *string `json:"sandboxPlatform,omitempty"`
}
