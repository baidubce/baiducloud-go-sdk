package apm

type ExperimentScoreRange struct {
	Id          *string   `json:"id,omitempty"`
	MinScore    *float64  `json:"minScore,omitempty"`
	MaxScore    *float64  `json:"maxScore,omitempty"`
	ScoreValues []*string `json:"scoreValues,omitempty"`
}
