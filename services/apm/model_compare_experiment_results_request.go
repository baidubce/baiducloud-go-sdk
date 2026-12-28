package apm

type CompareExperimentResultsRequest struct {
	BaseExperimentRunId    *string                 `json:"baseExperimentRunId,omitempty"`
	CompareExprimentRunIds []*string               `json:"compareExprimentRunIds,omitempty"`
	State                  *string                 `json:"state,omitempty"`
	EvaluationState        *string                 `json:"evaluationState,omitempty"`
	EvaluationResults      []*ExperimentScoreRange `json:"evaluationResults,omitempty"`
	EvaluationResultsDelta []*ExperimentScoreDelta `json:"evaluationResultsDelta,omitempty"`
	DatasetRecords         []*Filter               `json:"datasetRecords,omitempty"`
	PageNo                 *int32                  `json:"pageNo,omitempty"`
	PageSize               *int32                  `json:"pageSize,omitempty"`
	DatasetRecordId        *string                 `json:"datasetRecordId,omitempty"`
}
