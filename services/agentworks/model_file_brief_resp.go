package agentworks

type FileBriefResp struct {
	FileId     *string `json:"fileId,omitempty"`
	Name       *string `json:"name,omitempty"`
	Path       *string `json:"path,omitempty"`
	Source     *string `json:"source,omitempty"`
	MimeType   *string `json:"mimeType,omitempty"`
	SizeBytes  *int64  `json:"sizeBytes,omitempty"`
	AgentId    *string `json:"agentId,omitempty"`
	SessionId  *string `json:"sessionId,omitempty"`
	CreateTime *string `json:"createTime,omitempty"`
	UpdateTime *string `json:"updateTime,omitempty"`
}
