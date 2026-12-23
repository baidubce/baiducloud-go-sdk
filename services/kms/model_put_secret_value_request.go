package kms

type PutSecretValueRequest struct {
	Action        *string `json:"-"`
	SecretId      *string `json:"SecretId,omitempty"`
	SecretVersion *string `json:"SecretVersion,omitempty"`
	SecretData    *string `json:"SecretData,omitempty"`
}
