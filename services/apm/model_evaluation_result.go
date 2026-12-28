package apm

type EvaluationResult struct {
	Id                *string   `json:"id,omitempty"`
	EvaluatorId       *string   `json:"evaluatorId,omitempty"`
	EvaluatorName     *string   `json:"evaluatorName,omitempty"`
	SessionId         *string   `json:"sessionId,omitempty"`
	Service           *string   `json:"service,omitempty"`
	State             *string   `json:"state,omitempty"`
	StateReason       *string   `json:"stateReason,omitempty"`
	ScoreType         *string   `json:"scoreType,omitempty"`
	Score             *float64  `json:"score,omitempty"`
	NormalizedScore   *float64  `json:"normalizedScore,omitempty"`
	ScoreValues       []*string `json:"scoreValues,omitempty"`
	DurationMs        *int64    `json:"durationMs,omitempty"`
	InputTokenCount   *int64    `json:"inputTokenCount,omitempty"`
	OutputTokenCount  *int64    `json:"outputTokenCount,omitempty"`
	TotalTokenCount   *int64    `json:"totalTokenCount,omitempty"`
	Method            *string   `json:"method,omitempty"`
	ModelName         *string   `json:"modelName,omitempty"`
	StartedTimestamp  *int64    `json:"startedTimestamp,omitempty"`
	FinishedTimestamp *int64    `json:"finishedTimestamp,omitempty"`
	TraceId           *string   `json:"traceId,omitempty"`
	DatasetRecordId   *string   `json:"datasetRecordId,omitempty"`
}
