package aihc

type ServiceChangeRecord struct {
	ChangeId    *string `json:"changeId,omitempty"`
	Prev        *string `json:"prev,omitempty"`
	ChangeType  *int32  `json:"changeType,omitempty"`
	Description *string `json:"description,omitempty"`
	Creator     *string `json:"creator,omitempty"`
	CreatedAt   *int32  `json:"createdAt,omitempty"`
}
