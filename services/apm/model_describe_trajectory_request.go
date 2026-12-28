package apm

type DescribeTrajectoryRequest struct {
	StartTime *string `json:"startTime,omitempty"`
	TraceId   *string `json:"traceId,omitempty"`
}
