package bls

type BatchDeleteTasksV2Request struct {
	Tasks []*Task `json:"tasks,omitempty"`
}
