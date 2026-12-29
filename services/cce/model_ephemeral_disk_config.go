package cce

type EphemeralDiskConfig struct {
	DiskPath    *string `json:"diskPath,omitempty"`
	StorageType *string `json:"storageType,omitempty"`
	SizeInGB    *int32  `json:"sizeInGB,omitempty"`
	DataDevice  *string `json:"dataDevice,omitempty"`
}
