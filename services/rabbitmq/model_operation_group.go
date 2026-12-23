package rabbitmq

type OperationGroup struct {
	GroupName *string `json:"groupName,omitempty"`
	State     *string `json:"state,omitempty"`
	Analysis  *bool   `json:"analysis,omitempty"`
	Diagnosis *string `json:"diagnosis,omitempty"`
}
