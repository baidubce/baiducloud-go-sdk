package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluationResultResponse struct {
	bce.BaseResponse
	Success              *bool                      `json:"success,omitempty"`
	Code                 *string                    `json:"code,omitempty"`
	Message              *string                    `json:"message,omitempty"`
	RequestId            *string                    `json:"requestId,omitempty"`
	Id                   *string                    `json:"id,omitempty"`
	EvaluationRunId      *string                    `json:"evaluationRunId,omitempty"`
	EvaluationStrategyId *string                    `json:"evaluationStrategyId,omitempty"`
	EvaluatorId          *string                    `json:"evaluatorId,omitempty"`
	EvaluatorName        *string                    `json:"evaluatorName,omitempty"`
	State                *string                    `json:"state,omitempty"`
	StateReason          *string                    `json:"stateReason,omitempty"`
	ScoreType            *string                    `json:"scoreType,omitempty"`
	Score                *float64                   `json:"score,omitempty"`
	NormalizedScore      *float64                   `json:"normalizedScore,omitempty"`
	ScoreValues          []*string                  `json:"scoreValues,omitempty"`
	Metadata             *EvalResultMetadata        `json:"metadata,omitempty"`
	Parameters           []*EvalResultParameter     `json:"parameters,omitempty"`
	Prompt               *string                    `json:"prompt,omitempty"`
	Output               *EvalResultOutput          `json:"output,omitempty"`
	Execution            *EvalResultExecutionDetail `json:"execution,omitempty"`
}
