package apm

type ExperimentResult struct {
	DatasetRecord             *ExperimentDatasetRecord    `json:"datasetRecord,omitempty"`
	State                     *string                     `json:"state,omitempty"`
	Output                    *string                     `json:"output,omitempty"`
	InputTokens               *int64                      `json:"inputTokens,omitempty"`
	OutputTokens              *int64                      `json:"outputTokens,omitempty"`
	Ttft                      *float64                    `json:"ttft,omitempty"`
	EvaluationNormalizedScore *float64                    `json:"evaluationNormalizedScore,omitempty"`
	BeginTimestamp            *int64                      `json:"beginTimestamp,omitempty"`
	EndTimestamp              *int64                      `json:"endTimestamp,omitempty"`
	TraceId                   *string                     `json:"traceId,omitempty"`
	EvaluationResults         []*ExperimentEvaluatorScore `json:"evaluationResults,omitempty"`
}
