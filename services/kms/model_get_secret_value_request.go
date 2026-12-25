package kms

type GetSecretValueRequest struct {
	SecretId      *string `json:"SecretId,omitempty"`
	SecretVersion *string `json:"SecretVersion,omitempty"`
	SecretStage   *string `json:"SecretStage,omitempty"`
}
