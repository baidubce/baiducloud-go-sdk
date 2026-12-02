package bls

type ParseSampleLogV3Request struct {
	Parse         *string        `json:"-"`
	ProcessType   *string        `json:"processType,omitempty"`
	ProcessConfig *ProcessConfig `json:"processConfig,omitempty"`
}
