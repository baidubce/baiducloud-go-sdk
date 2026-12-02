package bls

type UpdatePipelineTaskRequest struct {
	PipelineId     *string         `json:"-"`
	Name           *string         `json:"name,omitempty"`
	Src            []*PipelineSrc  `json:"src,omitempty"`
	Dsl            *string         `json:"dsl,omitempty"`
	Dest           []*PipelineDest `json:"dest,omitempty"`
	PostMode       *int32          `json:"postMode,omitempty"`
	KeepFailureLog *bool           `json:"keepFailureLog,omitempty"`
	FailureLogKey  *string         `json:"failureLogKey,omitempty"`
}
