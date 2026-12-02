package bls

type BatchPauseTasksV2Request struct {
	Tasks []*Task `json:"tasks,omitempty"`
}
