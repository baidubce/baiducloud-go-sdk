package apm

type LLMSessionTraceItem struct {
	TraceId      *string   `json:"traceId,omitempty"`
	StartTime    *string   `json:"startTime,omitempty"`
	EndTime      *string   `json:"endTime,omitempty"`
	Duration     *int64    `json:"duration,omitempty"`
	UserId       *string   `json:"userId,omitempty"`
	InputTokens  *int64    `json:"inputTokens,omitempty"`
	OutputTokens *int64    `json:"outputTokens,omitempty"`
	TotalTokens  *int64    `json:"totalTokens,omitempty"`
	Input        *string   `json:"input,omitempty"`
	Output       *string   `json:"output,omitempty"`
	Models       []*string `json:"models,omitempty"`
	Tools        []*string `json:"tools,omitempty"`
}
