package aihc

type InsGroupStatus struct {
	Id            *string    `json:"id,omitempty"`
	Masters       []*InsInfo `json:"masters,omitempty"`
	Workers       []*InsInfo `json:"workers,omitempty"`
	Status        *string    `json:"status,omitempty"`
	Blocked       *bool      `json:"blocked,omitempty"`
	CreatedAt     *int32     `json:"createdAt,omitempty"`
	AvailablePods *int32     `json:"availablePods,omitempty"`
	TotalPods     *int32     `json:"totalPods,omitempty"`
}
