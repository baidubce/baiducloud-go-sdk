package apm

type ExperimentLLM struct {
	Id              *string                    `json:"id,omitempty"`
	ModelParameters *ExperimentModelParameters `json:"modelParameters,omitempty"`
	PromptTemplate  []*PromptMessage           `json:"promptTemplate,omitempty"`
}
