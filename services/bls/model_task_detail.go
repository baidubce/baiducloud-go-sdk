package bls

type TaskDetail struct {
	Status *TaskStatus  `json:"status,omitempty"`
	Config *interface{} `json:"config,omitempty"`
}
