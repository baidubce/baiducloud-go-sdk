package kms

type KeyMetadata struct {
	KeyId          *string `json:"keyId,omitempty"`
	CreationDate   *string `json:"creationDate,omitempty"`
	KeyState       *string `json:"keyState,omitempty"`
	Description    *string `json:"description,omitempty"`
	Region         *string `json:"region,omitempty"`
	Origin         *string `json:"origin,omitempty"`
	KeySpec        *string `json:"keySpec,omitempty"`
	KeyUsage       *string `json:"keyUsage,omitempty"`
	ProtectedBy    *string `json:"protectedBy,omitempty"`
	DeletionDate   *string `json:"deletionDate,omitempty"`
	RotateCycle    *int32  `json:"rotateCycle,omitempty"`
	NextRotateTime *string `json:"nextRotateTime,omitempty"`
}
