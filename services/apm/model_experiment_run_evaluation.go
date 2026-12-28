package apm

type ExperimentRunEvaluation struct {
	Evaluators []*ExperimentRunEvaluatorRef `json:"evaluators,omitempty"`
	LlmApiId   *string                      `json:"llmApiId,omitempty"`
	LlmApiName *string                      `json:"llmApiName,omitempty"`
}
