package apm

type CreateEvaluationStrategyRequest struct {
	Name        *string               `json:"name,omitempty"`
	Description *string               `json:"description,omitempty"`
	Datasource  *EvalDatasource       `json:"datasource,omitempty"`
	Evaluators  []*EvaluatorReference `json:"evaluators,omitempty"`
}
