package kms

type GetSecretInfoRequest struct {
	Action   *string `json:"-"`
	SecretId *string `json:"SecretId,omitempty"`
}
