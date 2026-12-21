package agentworks

type QueryMcpListRequest struct {
	NamePrefix *string `json:"namePrefix,omitempty"`
	ServerType *string `json:"serverType,omitempty"`
	PageNo     *int32  `json:"pageNo,omitempty"`
	PageSize   *int32  `json:"pageSize,omitempty"`
}
