package kms

type CreateKeyRequest struct {
	Action      *string `json:"-"`
	KeySpec     *string `json:"keySpec,omitempty"`
	ProtectedBy *string `json:"protectedBy,omitempty"`
	Origin      *string `json:"origin,omitempty"`
	Description *string `json:"description,omitempty"`
	KeyUsage    *string `json:"keyUsage,omitempty"`
	RotateCycle *int32  `json:"rotateCycle,omitempty"`
}
