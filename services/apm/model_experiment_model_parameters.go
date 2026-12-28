package apm

type ExperimentModelParameters struct {
	Temperature      *float64  `json:"temperature,omitempty"`
	TopP             *float64  `json:"topP,omitempty"`
	PresencePenalty  *float64  `json:"presencePenalty,omitempty"`
	FrequencyPenalty *float64  `json:"frequencyPenalty,omitempty"`
	MaxTokens        *int32    `json:"maxTokens,omitempty"`
	TopK             *int32    `json:"topK,omitempty"`
	StopSequences    []*string `json:"stopSequences,omitempty"`
}
