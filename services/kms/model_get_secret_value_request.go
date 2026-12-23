package kms

type GetSecretValueRequest struct {
	Action        *string `json:"-"`
	SecretId      *string `json:"SecretId,omitempty"`
	SecretVersion *string `json:"SecretVersion,omitempty"`
	SecretStage   *string `json:"SecretStage,omitempty"`
}
