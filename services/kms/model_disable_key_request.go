package kms

type DisableKeyRequest struct {
	KeyId *string `json:"keyId,omitempty"`
}
