package kms

type EnableRotationRequest struct {
	KeyId       *string `json:"keyId,omitempty"`
	RotateCycle *int32  `json:"rotateCycle,omitempty"`
}
