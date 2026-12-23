package kms

type DecryptRequest struct {
	Action        *string `json:"-"`
	KeyId         *string `json:"keyId,omitempty"`
	Ciphertext    *string `json:"ciphertext,omitempty"`
	AlgorithmMode *string `json:"algorithmMode,omitempty"`
}
