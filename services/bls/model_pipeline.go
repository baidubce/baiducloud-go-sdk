package bls

type Pipeline struct {
	Id             *string         `json:"id,omitempty"`
	Name           *string         `json:"name,omitempty"`
	Src            []*PipelineSrc  `json:"src,omitempty"`
	Dsl            *string         `json:"dsl,omitempty"`
	Dest           []*PipelineDest `json:"dest,omitempty"`
	IsPreprocessor *bool           `json:"isPreprocessor,omitempty"`
	PostMode       *int32          `json:"postMode,omitempty"`
	State          *string         `json:"state,omitempty"`
	KeepFailureLog *bool           `json:"keepFailureLog,omitempty"`
	FailureLogKey  *string         `json:"failureLogKey,omitempty"`
	CreatedTime    *string         `json:"createdTime,omitempty"`
	UpdatedTime    *string         `json:"updatedTime,omitempty"`
}
