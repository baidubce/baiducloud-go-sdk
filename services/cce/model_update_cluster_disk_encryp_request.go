package cce

type UpdateClusterDiskEncrypRequest struct {
	ClusterID              *string                 `json:"-"`
	ConfigureKMSEncryption *ConfigureKMSEncryption `json:"configureKMSEncryption,omitempty"`
}
