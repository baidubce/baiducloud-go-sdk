package apm

type LLMUser struct {
	UserId          *string  `json:"userId,omitempty"`
	SessionCount    *int32   `json:"sessionCount,omitempty"`
	TraceCount      *int32   `json:"traceCount,omitempty"`
	SpanCount       *int32   `json:"spanCount,omitempty"`
	LlmCallCount    *int32   `json:"llmCallCount,omitempty"`
	InputTokens     *int32   `json:"inputTokens,omitempty"`
	OutputTokens    *int32   `json:"outputTokens,omitempty"`
	TotalTokens     *int32   `json:"totalTokens,omitempty"`
	DurationSeconds *float64 `json:"durationSeconds,omitempty"`
	LastActiveTime  *string  `json:"lastActiveTime,omitempty"`
}
