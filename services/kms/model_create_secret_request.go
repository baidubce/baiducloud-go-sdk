package kms

type CreateSecretRequest struct {
	Action           *string         `json:"-"`
	SecreteName      *string         `json:"SecreteName,omitempty"`
	SecretType       *string         `json:"SecretType,omitempty"`
	SecretData       *string         `json:"SecretData,omitempty"`
	KmsKeyId         *string         `json:"KmsKeyId,omitempty"`
	RdsInstanceId    *string         `json:"RdsInstanceId,omitempty"`
	BccInstanceId    *string         `json:"BccInstanceId,omitempty"`
	Description      *string         `json:"Description,omitempty"`
	RotateEnable     *bool           `json:"RotateEnable,omitempty"`
	RotateInterval   *int32          `json:"RotateInterval,omitempty"`
	SecretVersion    *string         `json:"SecretVersion,omitempty"`
	Accounts         []*AccountModel `json:"Accounts,omitempty"`
	AccountsAccount  *string         `json:"Accounts[].Account,omitempty"`
	AccountsPassword *string         `json:"Accounts[].Password,omitempty"`
	UserName         *string         `json:"UserName,omitempty"`
	Password         *string         `json:"Password,omitempty"`
	PrivateKey       *string         `json:"PrivateKey,omitempty"`
	PublicKey        *string         `json:"PublicKey,omitempty"`
}
