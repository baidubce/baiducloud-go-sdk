package agentworks

type DefBriefResp struct {
	AgentId     *string `json:"agentId,omitempty"`
	AgentName   *string `json:"agentName,omitempty"`
	Description *string `json:"description,omitempty"`
	Version     *int64  `json:"version,omitempty"`
	HarnessType *string `json:"harnessType,omitempty"`
	Status      *string `json:"status,omitempty"`
	CreateTime  *string `json:"createTime,omitempty"`
	UpdateTime  *string `json:"updateTime,omitempty"`
}
