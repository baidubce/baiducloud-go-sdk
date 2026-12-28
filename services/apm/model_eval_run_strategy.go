package apm

type EvalRunStrategy struct {
	Mode                *string  `json:"mode,omitempty"`
	SampleRate          *float64 `json:"sampleRate,omitempty"`
	TotalSampleCount    *int32   `json:"totalSampleCount,omitempty"`
	SampleCount         *int32   `json:"sampleCount,omitempty"`
	SamplePeriodSeconds *int32   `json:"samplePeriodSeconds,omitempty"`
	BeginTimestamp      *string  `json:"beginTimestamp,omitempty"`
	EndTimestamp        *string  `json:"endTimestamp,omitempty"`
}
