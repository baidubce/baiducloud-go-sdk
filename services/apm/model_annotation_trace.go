package apm

type AnnotationTrace struct {
	TraceId   *string `json:"traceId,omitempty"`
	StartTime *string `json:"startTime,omitempty"`
	EndTime   *string `json:"endTime,omitempty"`
}
