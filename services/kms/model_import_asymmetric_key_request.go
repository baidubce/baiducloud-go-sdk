package kms

type ImportAsymmetricKeyRequest struct {
	Action                             *string      `json:"-"`
	KeyId                              *string      `json:"keyId,omitempty"`
	ImportToken                        *string      `json:"importToken,omitempty"`
	EncryptedKeyEncryptionKey          *string      `json:"encryptedKeyEncryptionKey,omitempty"`
	AsymmetricKeySpec                  *string      `json:"asymmetricKeySpec,omitempty"`
	AsymmetricKeyUsage                 *string      `json:"asymmetricKeyUsage,omitempty"`
	EncryptedRsaKey                    *interface{} `json:"encryptedRsaKey,omitempty"`
	EncryptedRsaKeyPublicKeyDer        *string      `json:"encryptedRsaKey.publicKeyDer,omitempty"`
	EncryptedRsaKeyEncryptedD          *string      `json:"encryptedRsaKey.encryptedD,omitempty"`
	EncryptedRsaKeyEncryptedP          *string      `json:"encryptedRsaKey.encryptedP,omitempty"`
	EncryptedRsaKeyEncryptedQ          *string      `json:"encryptedRsaKey.encryptedQ,omitempty"`
	EncryptedRsaKeyEncryptedDp         *string      `json:"encryptedRsaKey.encryptedDp,omitempty"`
	EncryptedRsaKeyEncryptedDq         *string      `json:"encryptedRsaKey.encryptedDq,omitempty"`
	EncryptedRsaKeyEncryptedQinv       *string      `json:"encryptedRsaKey.encryptedQinv,omitempty"`
	EncryptedSm2Key                    *interface{} `json:"encryptedSm2Key,omitempty"`
	EncryptedSm2KeyPublicKeyDer        *string      `json:"encryptedSm2Key.publicKeyDer,omitempty"`
	EncryptedSm2KeyEncryptedPrivateKey *string      `json:"encryptedSm2Key.encryptedPrivateKey,omitempty"`
}
