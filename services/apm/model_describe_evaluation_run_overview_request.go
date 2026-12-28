package apm

type DescribeEvaluationRunOverviewRequest struct {
	EvaluationRunId *string `json:"evaluationRunId,omitempty"`
	BeginTimestamp  *int64  `json:"beginTimestamp,omitempty"`
	EndTimestamp    *int64  `json:"endTimestamp,omitempty"`
}
