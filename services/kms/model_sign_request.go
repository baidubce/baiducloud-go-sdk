package kms

type SignRequest struct {
	KeyId       *string `json:"keyId,omitempty"`
	Algorithm   *string `json:"algorithm,omitempty"`
	Message     *string `json:"message,omitempty"`
	KeyVersion  *string `json:"keyVersion,omitempty"`
	MessageType *string `json:"messageType,omitempty"`
}
