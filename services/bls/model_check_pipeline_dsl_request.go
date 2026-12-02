package bls

type CheckPipelineDSLRequest struct {
	Dsl  *string           `json:"dsl,omitempty"`
	Dest []*PipelineObject `json:"dest,omitempty"`
	Src  []*PipelineObject `json:"src,omitempty"`
}
