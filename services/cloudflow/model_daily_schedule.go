package cloudflow

type DailySchedule struct {
	Start *string `json:"start,omitempty"`
	End   *string `json:"end,omitempty"`
}
