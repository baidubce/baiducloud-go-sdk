package apm

type AlarmEventMetric struct {
	Name             *string  `json:"name,omitempty"`
	DisplayName      *string  `json:"displayName,omitempty"`
	Threshold        *float64 `json:"threshold,omitempty"`
	Unit             *string  `json:"unit,omitempty"`
	DisplayThreshold *float64 `json:"displayThreshold,omitempty"`
	DisplayUnit      *string  `json:"displayUnit,omitempty"`
}
