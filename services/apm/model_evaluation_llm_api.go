package apm

type EvaluationLLMApi struct {
	Id                      *string  `json:"id,omitempty"`
	Name                    *string  `json:"name,omitempty"`
	Description             *string  `json:"description,omitempty"`
	CreatedTimestamp        *string  `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp        *string  `json:"updatedTimestamp,omitempty"`
	Source                  *string  `json:"source,omitempty"`
	Protocol                *string  `json:"protocol,omitempty"`
	Endpoint                *string  `json:"endpoint,omitempty"`
	ApiKey                  *string  `json:"apiKey,omitempty"`
	ModelName               *string  `json:"modelName,omitempty"`
	TimeoutSeconds          *float64 `json:"timeoutSeconds,omitempty"`
	MaxPromptTokenCount     *int32   `json:"maxPromptTokenCount,omitempty"`
	MaxCompletionTokenCount *int32   `json:"maxCompletionTokenCount,omitempty"`
}
