package apm

type ExperimentRun struct {
	Id                        *string                     `json:"id,omitempty"`
	Name                      *string                     `json:"name,omitempty"`
	CreatedTimestamp          *string                     `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp          *string                     `json:"updatedTimestamp,omitempty"`
	CompletedTimestamp        *string                     `json:"completedTimestamp,omitempty"`
	State                     *string                     `json:"state,omitempty"`
	Reason                    *string                     `json:"reason,omitempty"`
	ExperimentStrategy        *ExperimentRunStrategy      `json:"experimentStrategy,omitempty"`
	Dataset                   *ExperimentRunDataset       `json:"dataset,omitempty"`
	ExecuteType               *string                     `json:"executeType,omitempty"`
	Target                    *ExperimentRunTarget        `json:"target,omitempty"`
	SuccessResultCount        *int64                      `json:"successResultCount,omitempty"`
	FailedResultCount         *int64                      `json:"failedResultCount,omitempty"`
	TotalTokenCount           *int64                      `json:"totalTokenCount,omitempty"`
	EvaluationNormalizedScore *float64                    `json:"evaluationNormalizedScore,omitempty"`
	EvaluationResults         []*ExperimentEvaluatorScore `json:"evaluationResults,omitempty"`
}
