package bls

type DebugPipelineDSLRequest struct {
	Dsl        *string   `json:"dsl,omitempty"`
	SampleLogs []*string `json:"sampleLogs,omitempty"`
}
