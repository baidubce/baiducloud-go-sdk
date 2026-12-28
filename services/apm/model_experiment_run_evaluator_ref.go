package apm

type ExperimentRunEvaluatorRef struct {
	Id         *string                `json:"id,omitempty"`
	Parameters []*EvalResultParameter `json:"parameters,omitempty"`
}
