package apm

type CreateExperimentStrategyRequest struct {
	Name        *string                              `json:"name,omitempty"`
	Description *string                              `json:"description,omitempty"`
	DatasetId   *string                              `json:"datasetId,omitempty"`
	Evaluation  *ExperimentStrategyEvaluationRequest `json:"evaluation,omitempty"`
}
