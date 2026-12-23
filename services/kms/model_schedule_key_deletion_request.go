package kms

type ScheduleKeyDeletionRequest struct {
	Action              *string `json:"-"`
	KeyId               *string `json:"keyId,omitempty"`
	PendingWindowInDays *int32  `json:"pendingWindowInDays,omitempty"`
}
