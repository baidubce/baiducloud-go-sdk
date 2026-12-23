package kms

type ImportKeyRequest struct {
	Action       *string `json:"-"`
	KeyId        *string `json:"keyId,omitempty"`
	ImportToken  *string `json:"importToken,omitempty"`
	EncryptedKey *string `json:"encryptedKey,omitempty"`
	KeySpec      *string `json:"keySpec,omitempty"`
	KeyUsage     *string `json:"keyUsage,omitempty"`
}
