package apm

type EvalResultExecutionDetail struct {
	Method            *string            `json:"method,omitempty"`
	LlmApiId          *string            `json:"llmApiId,omitempty"`
	ModelName         *string            `json:"modelName,omitempty"`
	Skills            []*EvalResultSkill `json:"skills,omitempty"`
	StartedTimestamp  *int64             `json:"startedTimestamp,omitempty"`
	FinishedTimestamp *int64             `json:"finishedTimestamp,omitempty"`
	DurationMs        *int64             `json:"durationMs,omitempty"`
	InputTokenCount   *int64             `json:"inputTokenCount,omitempty"`
	OutputTokenCount  *int64             `json:"outputTokenCount,omitempty"`
	TotalTokenCount   *int64             `json:"totalTokenCount,omitempty"`
}
