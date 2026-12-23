package kms

type EnableRotationRequest struct {
	Action      *string `json:"-"`
	KeyId       *string `json:"keyId,omitempty"`
	RotateCycle *int32  `json:"rotateCycle,omitempty"`
}
