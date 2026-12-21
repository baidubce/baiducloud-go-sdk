package agentworks

type QueryFileListRequest struct {
	Source    *string `json:"source,omitempty"`
	AgentId   *string `json:"agentId,omitempty"`
	SessionId *string `json:"sessionId,omitempty"`
	FileId    *string `json:"fileId,omitempty"`
	Name      *string `json:"name,omitempty"`
	PageNo    *int32  `json:"pageNo,omitempty"`
	PageSize  *int32  `json:"pageSize,omitempty"`
}
