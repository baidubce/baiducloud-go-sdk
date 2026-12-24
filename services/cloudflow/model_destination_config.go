package cloudflow

type DestinationConfig struct {
	Ak           *string `json:"ak,omitempty"`
	Sk           *string `json:"sk,omitempty"`
	SessionToken *string `json:"sessionToken,omitempty"`
	Bucket       *string `json:"bucket,omitempty"`
	Prefix       *string `json:"prefix,omitempty"`
	Region       *string `json:"region,omitempty"`
	Acl          *string `json:"acl,omitempty"`
	StorageClass *string `json:"storageClass,omitempty"`
	Endpoint     *string `json:"endpoint,omitempty"`
	Provider     *string `json:"provider,omitempty"`
	RenameMode   *string `json:"renameMode,omitempty"`
	AppID        *string `json:"appID,omitempty"`
	SpaceToken   *string `json:"spaceToken,omitempty"`
}
