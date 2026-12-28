package apm

type ComparedExperimentRun struct {
	Id                        *string                     `json:"id,omitempty"`
	Name                      *string                     `json:"name,omitempty"`
	State                     *string                     `json:"state,omitempty"`
	Output                    *string                     `json:"output,omitempty"`
	InputTokens               *int64                      `json:"inputTokens,omitempty"`
	OutputTokens              *int64                      `json:"outputTokens,omitempty"`
	Ttft                      *float64                    `json:"ttft,omitempty"`
	EvaluationNormalizedScore *float64                    `json:"evaluationNormalizedScore,omitempty"`
	BeginTimestamp            *int64                      `json:"beginTimestamp,omitempty"`
	EndTimestamp              *int64                      `json:"endTimestamp,omitempty"`
	EvaluationResults         []*ExperimentEvaluatorScore `json:"evaluationResults,omitempty"`
	TraceId                   *string                     `json:"traceId,omitempty"`
}
