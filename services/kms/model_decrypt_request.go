package kms

type DecryptRequest struct {
	KeyId         *string `json:"keyId,omitempty"`
	Ciphertext    *string `json:"ciphertext,omitempty"`
	AlgorithmMode *string `json:"algorithmMode,omitempty"`
}
