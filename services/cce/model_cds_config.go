package cce

type CDSConfig struct {
	DiskPath    *string `json:"diskPath,omitempty"`
	StorageType *string `json:"storageType,omitempty"`
	CdsSize     *int32  `json:"cdsSize,omitempty"`
	SnapshotID  *string `json:"snapshotID,omitempty"`
	DataDevice  *string `json:"dataDevice,omitempty"`
}
