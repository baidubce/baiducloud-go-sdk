package apm

type EvalEvaluatorBinding struct {
	Id         *string               `json:"id,omitempty"`
	Parameters []*EvalParameterValue `json:"parameters,omitempty"`
}
