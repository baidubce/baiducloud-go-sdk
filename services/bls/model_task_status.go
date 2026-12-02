package bls

type TaskStatus struct {
	Id               *string      `json:"id,omitempty"`
	Name             *string      `json:"name,omitempty"`
	BlsType          *string      `json:"type,omitempty"`
	CreationDateTime *string      `json:"creationDateTime,omitempty"`
	UpdateDateTime   *string      `json:"updateDateTime,omitempty"`
	Status           *string      `json:"status,omitempty"`
	TaskStatus       *string      `json:"taskStatus,omitempty"`
	AgentStatus      *string      `json:"agentStatus,omitempty"`
	HostCount        *int32       `json:"hostCount,omitempty"`
	DestConfig       *interface{} `json:"destConfig,omitempty"`
	ErrorMessage     *string      `json:"errorMessage,omitempty"`
	TaskVersion      *string      `json:"taskVersion,omitempty"`
	Tags             []*Tag       `json:"tags,omitempty"`
	Creator          *string      `json:"creator,omitempty"`
	LogStoreStatus   *string      `json:"logStoreStatus,omitempty"`
}
