package kms

type PutSecretValueRequest struct {
	SecretId      *string `json:"SecretId,omitempty"`
	SecretVersion *string `json:"SecretVersion,omitempty"`
	SecretData    *string `json:"SecretData,omitempty"`
}
