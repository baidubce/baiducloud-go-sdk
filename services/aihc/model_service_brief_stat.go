package aihc

type ServiceBriefStat struct {
	Status       *int32  `json:"status,omitempty"`
	AvailableIns *int32  `json:"availableIns,omitempty"`
	TotalIns     *int32  `json:"totalIns,omitempty"`
	Hazard       *bool   `json:"hazard,omitempty"`
	Reason       *string `json:"reason,omitempty"`
}
