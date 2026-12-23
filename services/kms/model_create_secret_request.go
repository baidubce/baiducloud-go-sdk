package kms

type CreateSecretRequest struct {
	Action      *string `json:"-"`
	SecreteName *string `json:"SecreteName,omitempty"`
	SecretType  *string `json:"SecretType,omitempty"`
	// SecretData is a string. For RDS and BCC, pass the JSON-encoded RdsSecretData or SecretBccModel.
	SecretData     *string `json:"SecretData,omitempty"`
	KmsKeyId       *string `json:"KmsKeyId,omitempty"`
	RdsInstanceId  *string `json:"RdsInstanceId,omitempty"`
	BccInstanceId  *string `json:"BccInstanceId,omitempty"`
	Description    *string `json:"Description,omitempty"`
	RotateEnable   *bool   `json:"RotateEnable,omitempty"`
	RotateInterval *int32  `json:"RotateInterval,omitempty"`
	SecretVersion  *string `json:"SecretVersion,omitempty"`
}

// RdsSecretData is the payload encoded into SecretData for an RDS secret.
type RdsSecretData struct {
	Accounts []*AccountModel `json:"Accounts,omitempty"`
}
