package aihc

type CDSConfig struct {
	InstanceId  *string `json:"instanceId,omitempty"`
	StorageType *string `json:"storageType,omitempty"`
	Capacity    *int32  `json:"capacity,omitempty"`
	SourcePath  *string `json:"sourcePath,omitempty"`
}
