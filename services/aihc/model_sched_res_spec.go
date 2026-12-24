package aihc

type SchedResSpec struct {
	Cpus   *int32 `json:"cpus,omitempty"`
	Memory *int32 `json:"memory,omitempty"`
}
