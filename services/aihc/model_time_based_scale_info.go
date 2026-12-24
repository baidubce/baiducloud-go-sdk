package aihc

type TimeBasedScaleInfo struct {
	DesiredReplicas *int32  `json:"desiredReplicas,omitempty"`
	AihcType        *string `json:"type,omitempty"`
	Hour            *int32  `json:"hour,omitempty"`
	Minute          *int32  `json:"minute,omitempty"`
	Second          *int32  `json:"second,omitempty"`
	DayOfWeek       *int32  `json:"dayOfWeek,omitempty"`
	DayOfMonth      *int32  `json:"dayOfMonth,omitempty"`
	Cron            *string `json:"cron,omitempty"`
}
