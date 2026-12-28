package apm

type ExperimentStrategy struct {
	Id                 *string                       `json:"id,omitempty"`
	Name               *string                       `json:"name,omitempty"`
	Description        *string                       `json:"description,omitempty"`
	CreatedTimestamp   *string                       `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp   *string                       `json:"updatedTimestamp,omitempty"`
	DatasetId          *string                       `json:"datasetId,omitempty"`
	DatasetName        *string                       `json:"datasetName,omitempty"`
	Evaluation         *ExperimentStrategyEvaluation `json:"evaluation,omitempty"`
	DatasetRecordCount *int64                        `json:"datasetRecordCount,omitempty"`
}
