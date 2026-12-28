package apm

type DescribeEvaluationRunsRequest struct {
	EvaluationStrategyId *string   `json:"evaluationStrategyId,omitempty"`
	Name                 *string   `json:"name,omitempty"`
	State                *string   `json:"state,omitempty"`
	LlmApiIds            []*string `json:"llmApiIds,omitempty"`
	Mode                 *string   `json:"mode,omitempty"`
	OrderBy              *string   `json:"orderBy,omitempty"`
	Order                *string   `json:"order,omitempty"`
	PageNo               *int32    `json:"pageNo,omitempty"`
	PageSize             *int32    `json:"pageSize,omitempty"`
}
