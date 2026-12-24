package aihc

type ContainerStatus struct {
	ContainerStatus *string `json:"containerStatus,omitempty"`
	CreatedAt       *int32  `json:"createdAt,omitempty"`
	Reason          *string `json:"reason,omitempty"`
}
