package kms

type EncryptedRsaKey struct {
	PublicKeyDer  *string `json:"publicKeyDer,omitempty"`
	EncryptedD    *string `json:"encryptedD,omitempty"`
	EncryptedP    *string `json:"encryptedP,omitempty"`
	EncryptedQ    *string `json:"encryptedQ,omitempty"`
	EncryptedDp   *string `json:"encryptedDp,omitempty"`
	EncryptedDq   *string `json:"encryptedDq,omitempty"`
	EncryptedQinv *string `json:"encryptedQinv,omitempty"`
}
