package bls

type ParseSampleLogV3Request struct {
	ProcessType   *string        `json:"processType,omitempty"`
	ProcessConfig *ProcessConfig `json:"processConfig,omitempty"`
}
