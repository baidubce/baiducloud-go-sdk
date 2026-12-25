package kms

type EnableKeyRequest struct {
	KeyId *string `json:"keyId,omitempty"`
}
