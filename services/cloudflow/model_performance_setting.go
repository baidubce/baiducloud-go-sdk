package cloudflow

type PerformanceSetting struct {
	StartTime     *string `json:"startTime,omitempty"`
	EndTime       *string `json:"endTime,omitempty"`
	Qps           *int32  `json:"qps,omitempty"`
	BandWidthInMb *int32  `json:"bandWidthInMb,omitempty"`
}
