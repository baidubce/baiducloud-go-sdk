package apm

type AnnotationScoreStatistic struct {
	ScoreConfigId      *string                  `json:"scoreConfigId,omitempty"`
	ScoreConfigName    *string                  `json:"scoreConfigName,omitempty"`
	ScoreType          *string                  `json:"scoreType,omitempty"`
	MultiSelect        *bool                    `json:"multiSelect,omitempty"`
	TotalCount         *int32                   `json:"totalCount,omitempty"`
	ScoreDistribution  []*AnnotationScoreBucket `json:"scoreDistribution,omitempty"`
	ScoreRange         *AnnotationScoreRange    `json:"scoreRange,omitempty"`
	ScoreAvg           *float64                 `json:"scoreAvg,omitempty"`
	NormalizedScoreAvg *float64                 `json:"normalizedScoreAvg,omitempty"`
}
