package bls

type BatchStartTasksV2Request struct {
	Tasks []*Task `json:"tasks,omitempty"`
}
