package aihc

type InsStatus struct {
	Blocked             *bool   `json:"blocked,omitempty"`
	Status              *string `json:"status,omitempty"`
	CreatedAt           *int32  `json:"createdAt,omitempty"`
	AvailableContainers *int32  `json:"availableContainers,omitempty"`
	TotalContainers     *int32  `json:"totalContainers,omitempty"`
	PodIP               *string `json:"podIP,omitempty"`
	NodeIP              *string `json:"nodeIP,omitempty"`
	Reason              *string `json:"reason,omitempty"`
}
