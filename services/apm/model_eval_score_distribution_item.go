package apm

type EvalScoreDistributionItem struct {
	Value      *string  `json:"value,omitempty"`
	Count      *int64   `json:"count,omitempty"`
	LowerBound *float64 `json:"lowerBound,omitempty"`
	UpperBound *float64 `json:"upperBound,omitempty"`
	Others     *bool    `json:"others,omitempty"`
}
