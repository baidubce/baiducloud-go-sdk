package kms

type GenerateDataKeyRequest struct {
	Action        *string `json:"-"`
	KeyId         *string `json:"keyId,omitempty"`
	KeySpec       *string `json:"keySpec,omitempty"`
	NumberOfBytes *int32  `json:"numberOfBytes,omitempty"`
}
