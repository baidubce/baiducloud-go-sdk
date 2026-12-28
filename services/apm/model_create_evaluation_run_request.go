package apm

type CreateEvaluationRunRequest struct {
	Name                 *string          `json:"name,omitempty"`
	EvaluationStrategyId *string          `json:"evaluationStrategyId,omitempty"`
	LlmApiId             *string          `json:"llmApiId,omitempty"`
	RunStrategy          *EvalRunStrategy `json:"runStrategy,omitempty"`
}
