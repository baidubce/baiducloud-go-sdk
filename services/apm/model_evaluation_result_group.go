package apm

type EvaluationResultGroup struct {
	SessionId          *string             `json:"sessionId,omitempty"`
	Service            *string             `json:"service,omitempty"`
	NormalizedScoreAvg *float64            `json:"normalizedScoreAvg,omitempty"`
	TotalCount         *int64              `json:"totalCount,omitempty"`
	SuccessCount       *int64              `json:"successCount,omitempty"`
	FailedCount        *int64              `json:"failedCount,omitempty"`
	DataTimestamp      *int64              `json:"dataTimestamp,omitempty"`
	EvaluationResults  []*EvaluationResult `json:"evaluationResults,omitempty"`
	TraceId            *string             `json:"traceId,omitempty"`
	DatasetRecordId    *string             `json:"datasetRecordId,omitempty"`
}
