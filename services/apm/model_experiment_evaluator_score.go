package apm

type ExperimentEvaluatorScore struct {
	EvaluatorId       *string                      `json:"evaluatorId,omitempty"`
	EvaluatorName     *string                      `json:"evaluatorName,omitempty"`
	ScoreType         *string                      `json:"scoreType,omitempty"`
	NormalizedScore   *float64                     `json:"normalizedScore,omitempty"`
	ScoreDistribution []*EvalScoreDistributionItem `json:"scoreDistribution,omitempty"`
	Score             *float64                     `json:"score,omitempty"`
	ScoreValues       []*string                    `json:"scoreValues,omitempty"`
	StateReason       *string                      `json:"stateReason,omitempty"`
}
