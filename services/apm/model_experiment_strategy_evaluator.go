package apm

type ExperimentStrategyEvaluator struct {
	Id         *string                        `json:"id,omitempty"`
	Name       *string                        `json:"name,omitempty"`
	Parameters []*ExperimentStrategyParameter `json:"parameters,omitempty"`
}
