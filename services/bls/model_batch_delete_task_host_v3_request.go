package bls

type BatchDeleteTaskHostV3Request struct {
	TaskID    *string       `json:"-"`
	Instances []*InstanceV3 `json:"instances,omitempty"`
}
