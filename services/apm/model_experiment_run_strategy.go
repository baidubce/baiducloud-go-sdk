package apm

type ExperimentRunStrategy struct {
	Id         *string                  `json:"id,omitempty"`
	Name       *string                  `json:"name,omitempty"`
	DatasetId  *string                  `json:"datasetId,omitempty"`
	Evaluation *ExperimentRunEvaluation `json:"evaluation,omitempty"`
}
