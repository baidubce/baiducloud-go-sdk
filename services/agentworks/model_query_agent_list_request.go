package agentworks

type QueryAgentListRequest struct {
	AgentNamePrefix *string `json:"agentNamePrefix,omitempty"`
	HarnessType     *string `json:"harnessType,omitempty"`
	Status          *string `json:"status,omitempty"`
	PageNo          *int32  `json:"pageNo,omitempty"`
	PageSize        *int32  `json:"pageSize,omitempty"`
}
