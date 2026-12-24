package aihc

type InsInfo struct {
	InstanceId *string          `json:"instanceId,omitempty"`
	Status     *InsStatus       `json:"status,omitempty"`
	Containers []*ContainerInfo `json:"containers,omitempty"`
	Hazard     *bool            `json:"hazard,omitempty"`
}
