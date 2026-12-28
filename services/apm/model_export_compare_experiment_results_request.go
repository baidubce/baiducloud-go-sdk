package apm

type ExportCompareExperimentResultsRequest struct {
	BaseExperimentRunId    *string                 `json:"baseExperimentRunId,omitempty"`
	CompareExprimentRunIds []*string               `json:"compareExprimentRunIds,omitempty"`
	DatasetRecordId        *string                 `json:"datasetRecordId,omitempty"`
	State                  *string                 `json:"state,omitempty"`
	EvaluationState        *string                 `json:"evaluationState,omitempty"`
	EvaluationResults      []*ExperimentScoreRange `json:"evaluationResults,omitempty"`
	EvaluationResultsDelta []*ExperimentScoreDelta `json:"evaluationResultsDelta,omitempty"`
	DatasetRecords         []*Filter               `json:"datasetRecords,omitempty"`
	ExportFormat           *string                 `json:"exportFormat,omitempty"`
	ExportContents         []*string               `json:"exportContents,omitempty"`
}
