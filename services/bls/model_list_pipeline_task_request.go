package bls

type ListPipelineTaskRequest struct {
	Project             *string `json:"project,omitempty"`
	PipelineNamePattern *string `json:"pipelineNamePattern,omitempty"`
	PipelineIdPattern   *string `json:"pipelineIdPattern,omitempty"`
	LogStoreNamePattern *string `json:"logStoreNamePattern,omitempty"`
	State               *string `json:"state,omitempty"`
	Order               *string `json:"order,omitempty"`
	OrderBy             *string `json:"orderBy,omitempty"`
	PageNo              *int32  `json:"pageNo,omitempty"`
	PageSize            *int32  `json:"pageSize,omitempty"`
}
