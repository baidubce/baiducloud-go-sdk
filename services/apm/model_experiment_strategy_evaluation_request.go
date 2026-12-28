package apm

type ExperimentStrategyEvaluationRequest struct {
	Evaluators []*EvaluatorReference `json:"evaluators,omitempty"`
	LlmApiId   *string               `json:"llmApiId,omitempty"`
}
