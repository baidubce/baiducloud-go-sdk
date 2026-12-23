package kms

type EncryptRequest struct {
	Action        *string `json:"-"`
	KeyId         *string `json:"keyId,omitempty"`
	Plaintext     *string `json:"plaintext,omitempty"`
	AlgorithmMode *string `json:"algorithmMode,omitempty"`
}
