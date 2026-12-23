package kms

type EnableKeyRequest struct {
	Action *string `json:"-"`
	KeyId  *string `json:"keyId,omitempty"`
}
