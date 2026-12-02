package bls

type CreatePipelineTaskRequest struct {
	Name           *string         `json:"name,omitempty"`
	Src            []*PipelineSrc  `json:"src,omitempty"`
	Dsl            *string         `json:"dsl,omitempty"`
	Dest           []*PipelineDest `json:"dest,omitempty"`
	IsPreprocessor *bool           `json:"isPreprocessor,omitempty"`
	PostMode       *int32          `json:"postMode,omitempty"`
	KeepFailureLog *bool           `json:"keepFailureLog,omitempty"`
	FailureLogKey  *string         `json:"failureLogKey,omitempty"`
}
