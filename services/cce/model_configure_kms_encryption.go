package cce

type ConfigureKMSEncryption struct {
	Action   *string `json:"action,omitempty"`
	KmsKeyID *string `json:"kmsKeyID,omitempty"`
}
