package apm

type DescribeEvaluationResultGroupsRequest struct {
	EvaluationRunId       *string   `json:"evaluationRunId,omitempty"`
	Service               *string   `json:"service,omitempty"`
	EvaluatorName         *string   `json:"evaluatorName,omitempty"`
	SessionId             *string   `json:"sessionId,omitempty"`
	TraceId               *string   `json:"traceId,omitempty"`
	DatasetRecordId       *string   `json:"datasetRecordId,omitempty"`
	DataInput             *string   `json:"dataInput,omitempty"`
	ScoreValues           []*string `json:"scoreValues,omitempty"`
	State                 *string   `json:"state,omitempty"`
	BeginTimestamp        *int64    `json:"beginTimestamp,omitempty"`
	EndTimestamp          *int64    `json:"endTimestamp,omitempty"`
	MinNormalizedScore    *float64  `json:"minNormalizedScore,omitempty"`
	MaxNormalizedScore    *float64  `json:"maxNormalizedScore,omitempty"`
	MinNormalizedScoreAvg *float64  `json:"minNormalizedScoreAvg,omitempty"`
	MaxNormalizedScoreAvg *float64  `json:"maxNormalizedScoreAvg,omitempty"`
	PageNo                *int32    `json:"pageNo,omitempty"`
	PageSize              *int32    `json:"pageSize,omitempty"`
}
