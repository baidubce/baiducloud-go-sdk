package apm

type AnnotationScoreFilter struct {
	ScoreConfigId *string   `json:"scoreConfigId,omitempty"`
	MinScore      *float64  `json:"minScore,omitempty"`
	MaxScore      *float64  `json:"maxScore,omitempty"`
	ScoreValues   []*string `json:"scoreValues,omitempty"`
}
