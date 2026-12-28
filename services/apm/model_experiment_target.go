package apm

type ExperimentTarget struct {
	Agent *ExperimentAgent `json:"agent,omitempty"`
	Llm   *ExperimentLLM   `json:"llm,omitempty"`
}
