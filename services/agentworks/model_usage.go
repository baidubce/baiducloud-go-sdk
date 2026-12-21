package agentworks

type Usage struct {
	PromptTokens                           *int64       `json:"prompt_tokens,omitempty"`
	CompletionTokens                       *int64       `json:"completion_tokens,omitempty"`
	TotalTokens                            *int64       `json:"total_tokens,omitempty"`
	CompletionTokensDetails                *interface{} `json:"completion_tokens_details,omitempty"`
	CompletionTokensDetailsReasoningTokens *int64       `json:"completion_tokens_details.reasoning_tokens,omitempty"`
	CostUsd                                *float64     `json:"cost_usd,omitempty"`
	DurationMs                             *int64       `json:"duration_ms,omitempty"`
}
