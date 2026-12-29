package cce

type InstanceSet struct {
	InstanceSpec *InstanceSpec `json:"instanceSpec,omitempty"`
	Count        *int32        `json:"count,omitempty"`
}
