package apm

type Mapping struct {
	Input          []*string `json:"input,omitempty"`
	ExpectedOutput []*string `json:"expectedOutput,omitempty"`
	Metadata       []*string `json:"metadata,omitempty"`
}
