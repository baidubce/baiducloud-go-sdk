package apm

type ExportExperimentResultsRequest struct {
	ExperimentRunId   *string                 `json:"experimentRunId,omitempty"`
	DatasetRecordId   *string                 `json:"datasetRecordId,omitempty"`
	State             *string                 `json:"state,omitempty"`
	EvaluationState   *string                 `json:"evaluationState,omitempty"`
	EvaluationResults []*ExperimentScoreRange `json:"evaluationResults,omitempty"`
	DatasetRecords    []*Filter               `json:"datasetRecords,omitempty"`
	ExportFormat      *string                 `json:"exportFormat,omitempty"`
	ExportContents    []*string               `json:"exportContents,omitempty"`
}
