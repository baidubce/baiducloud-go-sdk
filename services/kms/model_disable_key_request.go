package kms

type DisableKeyRequest struct {
	Action *string `json:"-"`
	KeyId  *string `json:"keyId,omitempty"`
}
