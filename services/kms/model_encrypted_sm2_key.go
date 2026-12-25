package kms

type EncryptedSm2Key struct {
	PublicKeyDer        *string `json:"publicKeyDer,omitempty"`
	EncryptedPrivateKey *string `json:"encryptedPrivateKey,omitempty"`
}
