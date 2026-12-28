package apm

type ValidateEvaluationLLMApiRequest struct {
	Protocol       *string  `json:"protocol,omitempty"`
	Endpoint       *string  `json:"endpoint,omitempty"`
	ApiKey         *string  `json:"apiKey,omitempty"`
	ModelName      *string  `json:"modelName,omitempty"`
	TimeoutSeconds *float64 `json:"timeoutSeconds,omitempty"`
}
