package apm

type DescribeExperimentResultsRequest struct {
	ExperimentRunId   *string                 `json:"experimentRunId,omitempty"`
	State             *string                 `json:"state,omitempty"`
	EvaluationState   *string                 `json:"evaluationState,omitempty"`
	EvaluationResults []*ExperimentScoreRange `json:"evaluationResults,omitempty"`
	DatasetRecords    []*Filter               `json:"datasetRecords,omitempty"`
	Marker            *string                 `json:"marker,omitempty"`
	DatasetRecordId   *string                 `json:"datasetRecordId,omitempty"`
}
