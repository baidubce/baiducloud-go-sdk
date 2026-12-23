package kms

type ImportAsymmetricKeyRequest struct {
	Action                    *string          `json:"-"`
	KeyId                     *string          `json:"keyId,omitempty"`
	ImportToken               *string          `json:"importToken,omitempty"`
	EncryptedKeyEncryptionKey *string          `json:"encryptedKeyEncryptionKey,omitempty"`
	AsymmetricKeySpec         *string          `json:"asymmetricKeySpec,omitempty"`
	AsymmetricKeyUsage        *string          `json:"asymmetricKeyUsage,omitempty"`
	EncryptedRsaKey           *EncryptedRsaKey `json:"encryptedRsaKey,omitempty"`
	EncryptedSm2Key           *EncryptedSm2Key `json:"encryptedSm2Key,omitempty"`
}

type EncryptedRsaKey struct {
	PublicKeyDer  *string `json:"publicKeyDer,omitempty"`
	EncryptedD    *string `json:"encryptedD,omitempty"`
	EncryptedP    *string `json:"encryptedP,omitempty"`
	EncryptedQ    *string `json:"encryptedQ,omitempty"`
	EncryptedDp   *string `json:"encryptedDp,omitempty"`
	EncryptedDq   *string `json:"encryptedDq,omitempty"`
	EncryptedQinv *string `json:"encryptedQinv,omitempty"`
}

type EncryptedSm2Key struct {
	PublicKeyDer        *string `json:"publicKeyDer,omitempty"`
	EncryptedPrivateKey *string `json:"encryptedPrivateKey,omitempty"`
}
