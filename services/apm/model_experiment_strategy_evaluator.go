package apm

type ExperimentStrategyEvaluator struct {
	Id         *string                        `json:"id,omitempty"`
	Parameters []*ExperimentStrategyParameter `json:"parameters,omitempty"`
}
