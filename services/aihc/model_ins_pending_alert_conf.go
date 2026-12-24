package aihc

type InsPendingAlertConf struct {
	Enable      *bool  `json:"enable,omitempty"`
	DurationMin *int32 `json:"durationMin,omitempty"`
}
