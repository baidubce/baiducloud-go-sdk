package rds

type GroupMember struct {
	InstanceId      *string `json:"instanceId,omitempty"`
	InstanceIdShort *string `json:"instanceIdShort,omitempty"`
	Region          *string `json:"region,omitempty"`
	Azone           *string `json:"azone,omitempty"`
	Status          *string `json:"status,omitempty"`
	LockMode        *string `json:"lockMode,omitempty"`
	Name            *string `json:"name,omitempty"`
}
