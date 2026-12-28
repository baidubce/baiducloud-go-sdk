package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluationRunResponse struct {
	bce.BaseResponse
	Success                *bool                      `json:"success,omitempty"`
	Code                   *string                    `json:"code,omitempty"`
	Message                *string                    `json:"message,omitempty"`
	RequestId              *string                    `json:"requestId,omitempty"`
	Id                     *string                    `json:"id,omitempty"`
	Name                   *string                    `json:"name,omitempty"`
	LlmApiId               *string                    `json:"llmApiId,omitempty"`
	LlmApi                 *EvalRunLlmApi             `json:"llmApi,omitempty"`
	EvaluationStrategyId   *string                    `json:"evaluationStrategyId,omitempty"`
	EvaluationStrategyName *string                    `json:"evaluationStrategyName,omitempty"`
	CreatedTimestamp       *string                    `json:"createdTimestamp,omitempty"`
	BeginTimestamp         *string                    `json:"beginTimestamp,omitempty"`
	EndTimestamp           *string                    `json:"endTimestamp,omitempty"`
	State                  *string                    `json:"state,omitempty"`
	StateReason            *string                    `json:"stateReason,omitempty"`
	TotalCount             *int64                     `json:"totalCount,omitempty"`
	SuccessCount           *int64                     `json:"successCount,omitempty"`
	FailedCount            *int64                     `json:"failedCount,omitempty"`
	DataCount              *int64                     `json:"dataCount,omitempty"`
	NormalizedScoreAvg     *float64                   `json:"normalizedScoreAvg,omitempty"`
	TokenCountSum          *int64                     `json:"tokenCountSum,omitempty"`
	TokenCountAvg          *float64                   `json:"tokenCountAvg,omitempty"`
	DurationMsSum          *int64                     `json:"durationMsSum,omitempty"`
	DurationMsAvg          *float64                   `json:"durationMsAvg,omitempty"`
	EvaluatorSummaries     []*EvalRunEvaluatorSummary `json:"evaluatorSummaries,omitempty"`
	RunStrategy            *EvalRunMode               `json:"runStrategy,omitempty"`
}
