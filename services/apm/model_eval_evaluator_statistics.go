package apm

type EvalEvaluatorStatistics struct {
	EvaluatorId         *string                      `json:"evaluatorId,omitempty"`
	EvaluatorName       *string                      `json:"evaluatorName,omitempty"`
	Method              *string                      `json:"method,omitempty"`
	TotalCount          *int64                       `json:"totalCount,omitempty"`
	SuccessCount        *int64                       `json:"successCount,omitempty"`
	FailedCount         *int64                       `json:"failedCount,omitempty"`
	SuccessRate         *float64                     `json:"successRate,omitempty"`
	ScoreType           *string                      `json:"scoreType,omitempty"`
	ScoreRange          *EvalScoreRange              `json:"scoreRange,omitempty"`
	ScoreAvg            *float64                     `json:"scoreAvg,omitempty"`
	NormalizedScoreAvg  *float64                     `json:"normalizedScoreAvg,omitempty"`
	DurationMsAvg       *float64                     `json:"durationMsAvg,omitempty"`
	InputTokenCountSum  *int64                       `json:"inputTokenCountSum,omitempty"`
	OutputTokenCountSum *int64                       `json:"outputTokenCountSum,omitempty"`
	ScoreDistribution   []*EvalScoreDistributionItem `json:"scoreDistribution,omitempty"`
}
