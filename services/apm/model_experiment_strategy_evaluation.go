package apm

type ExperimentStrategyEvaluation struct {
	Evaluators []*ExperimentStrategyEvaluator `json:"evaluators,omitempty"`
	LlmApiId   *string                        `json:"llmApiId,omitempty"`
	LlmApiName *string                        `json:"llmApiName,omitempty"`
}
