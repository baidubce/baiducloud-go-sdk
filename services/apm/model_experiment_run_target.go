package apm

type ExperimentRunTarget struct {
	Agent *ExperimentRunTargetRef `json:"agent,omitempty"`
	Llm   *ExperimentRunLLMTarget `json:"llm,omitempty"`
}
