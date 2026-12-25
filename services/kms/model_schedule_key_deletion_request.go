package kms

type ScheduleKeyDeletionRequest struct {
	KeyId               *string `json:"keyId,omitempty"`
	PendingWindowInDays *int32  `json:"pendingWindowInDays,omitempty"`
}
