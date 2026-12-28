package apm

type ExperimentRunLLMTarget struct {
	Id              *string                    `json:"id,omitempty"`
	Name            *string                    `json:"name,omitempty"`
	ModelParameters *ExperimentModelParameters `json:"modelParameters,omitempty"`
	PromptTemplate  []*PromptMessage           `json:"promptTemplate,omitempty"`
}
