package apm

type CreateExperimentRunRequest struct {
	ExperimentStrategyId *string           `json:"experimentStrategyId,omitempty"`
	Name                 *string           `json:"name,omitempty"`
	ExecuteType          *string           `json:"executeType,omitempty"`
	Target               *ExperimentTarget `json:"target,omitempty"`
}
