package bls

type BatchAddTaskHostsV3Request struct {
	TaskID    *string       `json:"-"`
	Instances []*InstanceV3 `json:"instances,omitempty"`
}
