package apm

type DescribeExperimentResultsStatisticsRequest struct {
	ExperimentRunId *string `json:"experimentRunId,omitempty"`
	EvaluatorId     *string `json:"evaluatorId,omitempty"`
}
