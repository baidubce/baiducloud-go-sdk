package cloudflow

type DestinationConfigInfo struct {
	Provider     *string `json:"provider,omitempty"`
	Bucket       *string `json:"bucket,omitempty"`
	Prefix       *string `json:"prefix,omitempty"`
	Region       *string `json:"region,omitempty"`
	Endpoint     *string `json:"endpoint,omitempty"`
	Acl          *string `json:"acl,omitempty"`
	StorageClass *string `json:"storageClass,omitempty"`
	RenameMode   *string `json:"renameMode,omitempty"`
}
