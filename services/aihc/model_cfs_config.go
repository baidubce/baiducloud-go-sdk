package aihc

type CFSConfig struct {
	InstanceId *string `json:"instanceId,omitempty"`
	SourcePath *string `json:"sourcePath,omitempty"`
	MountPoint *string `json:"mountPoint,omitempty"`
}
