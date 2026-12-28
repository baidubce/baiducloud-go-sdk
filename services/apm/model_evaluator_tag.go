package apm

type EvaluatorTag struct {
	Name           *string `json:"name,omitempty"`
	EvaluatorCount *int32  `json:"evaluatorCount,omitempty"`
}
