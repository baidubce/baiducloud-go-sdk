package aihc

type ResourceSpec struct {
	Cpus             *int32   `json:"cpus,omitempty"`
	Memory           *int32   `json:"memory,omitempty"`
	AcceleratorCount *int32   `json:"acceleratorCount,omitempty"`
	AcceleratorCards *float32 `json:"acceleratorCards,omitempty"`
	AcceleratorType  *string  `json:"acceleratorType,omitempty"`
}
