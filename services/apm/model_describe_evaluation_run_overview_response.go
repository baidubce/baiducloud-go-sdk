package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeEvaluationRunOverviewResponse struct {
	bce.BaseResponse
	Success              *bool                      `json:"success,omitempty"`
	Code                 *string                    `json:"code,omitempty"`
	Message              *string                    `json:"message,omitempty"`
	RequestId            *string                    `json:"requestId,omitempty"`
	EvaluationRunId      *string                    `json:"evaluationRunId,omitempty"`
	EvaluationStrategyId *string                    `json:"evaluationStrategyId,omitempty"`
	Overview             *EvalOverviewStatistics    `json:"overview,omitempty"`
	EvaluatorStatistics  []*EvalEvaluatorStatistics `json:"evaluatorStatistics,omitempty"`
	Incomplete           *bool                      `json:"incomplete,omitempty"`
}
