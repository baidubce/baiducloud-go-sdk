package apm

type DescribeEvaluationResultsRequest struct {
	EvaluationRunId    *string   `json:"evaluationRunId,omitempty"`
	Service            *string   `json:"service,omitempty"`
	EvaluatorName      *string   `json:"evaluatorName,omitempty"`
	SessionId          *string   `json:"sessionId,omitempty"`
	TraceId            *string   `json:"traceId,omitempty"`
	DatasetRecordId    *string   `json:"datasetRecordId,omitempty"`
	DataInput          *string   `json:"dataInput,omitempty"`
	ScoreValues        []*string `json:"scoreValues,omitempty"`
	State              *string   `json:"state,omitempty"`
	BeginTimestamp     *int64    `json:"beginTimestamp,omitempty"`
	EndTimestamp       *int64    `json:"endTimestamp,omitempty"`
	MinNormalizedScore *float64  `json:"minNormalizedScore,omitempty"`
	MaxNormalizedScore *float64  `json:"maxNormalizedScore,omitempty"`
	Limit              *int32    `json:"limit,omitempty"`
	Marker             *string   `json:"marker,omitempty"`
}
