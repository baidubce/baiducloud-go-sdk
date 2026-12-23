package kms

type CalculateDigestRequest struct {
	Action        *string `json:"-"`
	KeyId         *string `json:"keyId,omitempty"`
	Message       *string `json:"message,omitempty"`
	Algorithm     *string `json:"algorithm,omitempty"`
	MessageNum    *int32  `json:"messageNum,omitempty"`
	MessageSum    *int32  `json:"messageSum,omitempty"`
	HashContextIn *string `json:"hashContextIn,omitempty"`
}
