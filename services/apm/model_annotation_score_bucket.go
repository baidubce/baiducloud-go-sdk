package apm

type AnnotationScoreBucket struct {
	LowerBound *float64 `json:"lowerBound,omitempty"`
	UpperBound *float64 `json:"upperBound,omitempty"`
	Count      *int32   `json:"count,omitempty"`
}
