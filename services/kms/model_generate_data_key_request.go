package kms

type GenerateDataKeyRequest struct {
	KeyId         *string `json:"keyId,omitempty"`
	KeySpec       *string `json:"keySpec,omitempty"`
	NumberOfBytes *int32  `json:"numberOfBytes,omitempty"`
}
