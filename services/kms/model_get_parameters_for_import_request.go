package kms

type GetParametersForImportRequest struct {
	KeyId             *string `json:"keyId,omitempty"`
	WrappingAlgorithm *string `json:"wrappingAlgorithm,omitempty"`
	WrappingKeySpec   *string `json:"wrappingKeySpec,omitempty"`
	PublicKeyEncoding *string `json:"publicKeyEncoding,omitempty"`
}
