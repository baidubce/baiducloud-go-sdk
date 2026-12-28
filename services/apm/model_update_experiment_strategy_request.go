package apm

type UpdateExperimentStrategyRequest struct {
	Id          *string                              `json:"id,omitempty"`
	Name        *string                              `json:"name,omitempty"`
	Description *string                              `json:"description,omitempty"`
	DatasetId   *string                              `json:"datasetId,omitempty"`
	Evaluation  *ExperimentStrategyEvaluationRequest `json:"evaluation,omitempty"`
}
