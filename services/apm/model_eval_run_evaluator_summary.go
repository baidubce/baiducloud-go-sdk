package apm

type EvalRunEvaluatorSummary struct {
	EvaluatorId        *string  `json:"evaluatorId,omitempty"`
	EvaluatorName      *string  `json:"evaluatorName,omitempty"`
	ScoreType          *string  `json:"scoreType,omitempty"`
	TotalCount         *int64   `json:"totalCount,omitempty"`
	SuccessCount       *int64   `json:"successCount,omitempty"`
	FailedCount        *int64   `json:"failedCount,omitempty"`
	ScoreSum           *float64 `json:"scoreSum,omitempty"`
	ScoreAvg           *float64 `json:"scoreAvg,omitempty"`
	NormalizedScoreAvg *float64 `json:"normalizedScoreAvg,omitempty"`
	TokenCountSum      *int64   `json:"tokenCountSum,omitempty"`
	TokenCountAvg      *float64 `json:"tokenCountAvg,omitempty"`
	DurationMsSum      *int64   `json:"durationMsSum,omitempty"`
	DurationMsAvg      *float64 `json:"durationMsAvg,omitempty"`
}
