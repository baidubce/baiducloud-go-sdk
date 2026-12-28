package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeExperimentResultsStatisticsResponse struct {
	bce.BaseResponse
	Success                     *bool                        `json:"success,omitempty"`
	Code                        *string                      `json:"code,omitempty"`
	Message                     *string                      `json:"message,omitempty"`
	RequestId                   *string                      `json:"requestId,omitempty"`
	EvaluationScoreDistribution []*EvalScoreDistributionItem `json:"evaluationScoreDistribution,omitempty"`
	EvaluationSuccessCount      *int64                       `json:"evaluationSuccessCount,omitempty"`
}
