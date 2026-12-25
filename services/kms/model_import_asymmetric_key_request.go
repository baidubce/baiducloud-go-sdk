package kms

type ImportAsymmetricKeyRequest struct {
	KeyId                     *string          `json:"keyId,omitempty"`
	ImportToken               *string          `json:"importToken,omitempty"`
	EncryptedKeyEncryptionKey *string          `json:"encryptedKeyEncryptionKey,omitempty"`
	AsymmetricKeySpec         *string          `json:"asymmetricKeySpec,omitempty"`
	AsymmetricKeyUsage        *string          `json:"asymmetricKeyUsage,omitempty"`
	EncryptedRsaKey           *EncryptedRsaKey `json:"encryptedRsaKey,omitempty"`
	EncryptedSm2Key           *EncryptedSm2Key `json:"encryptedSm2Key,omitempty"`
}
