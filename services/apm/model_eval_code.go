package apm

type EvalCode struct {
	Language       *string `json:"language,omitempty"`
	Source         *string `json:"source,omitempty"`
	TimeoutSeconds *int32  `json:"timeoutSeconds,omitempty"`
}
