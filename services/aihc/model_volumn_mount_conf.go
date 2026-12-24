package aihc

type VolumnMountConf struct {
	VolumnName *string `json:"volumnName,omitempty"`
	MountPath  *string `json:"mountPath,omitempty"`
	ReadOnly   *bool   `json:"readOnly,omitempty"`
}
