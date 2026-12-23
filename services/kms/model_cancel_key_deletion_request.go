package kms

type CancelKeyDeletionRequest struct {
	Action *string `json:"-"`
	KeyId  *string `json:"keyId,omitempty"`
}
