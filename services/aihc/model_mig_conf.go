package aihc

type MigConf struct {
	Enable     *bool   `json:"enable,omitempty"`
	CardLabel  *string `json:"cardLabel,omitempty"`
	GpuProduct *string `json:"gpuProduct,omitempty"`
}
