package apm

type EvalRunBrief struct {
	Id               *string          `json:"id,omitempty"`
	Name             *string          `json:"name,omitempty"`
	Mode             *string          `json:"mode,omitempty"`
	State            *string          `json:"state,omitempty"`
	LlmApiId         *string          `json:"llmApiId,omitempty"`
	LlmApi           *EvalLLMApiBrief `json:"llmApi,omitempty"`
	CreatedTimestamp *string          `json:"createdTimestamp,omitempty"`
	BeginTimestamp   *string          `json:"beginTimestamp,omitempty"`
}
