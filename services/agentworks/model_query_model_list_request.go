package agentworks

type QueryModelListRequest struct {
	Source          *string `json:"source,omitempty"`
	ModelNamePrefix *string `json:"modelNamePrefix,omitempty"`
	PageNo          *int32  `json:"pageNo,omitempty"`
	PageSize        *int32  `json:"pageSize,omitempty"`
}
