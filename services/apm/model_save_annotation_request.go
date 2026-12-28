package apm

type SaveAnnotationRequest struct {
	TraceId   *string             `json:"traceId,omitempty"`
	StartTime *string             `json:"startTime,omitempty"`
	EndTime   *string             `json:"endTime,omitempty"`
	QueueId   *string             `json:"queueId,omitempty"`
	Scores    []*AnnotationAnswer `json:"scores,omitempty"`
}
