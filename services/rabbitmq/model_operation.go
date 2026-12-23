package rabbitmq

type Operation struct {
	ActionId     *string `json:"actionId,omitempty"`
	Name         *string `json:"name,omitempty"`
	Status       *string `json:"status,omitempty"`
	OperationId  *string `json:"operationId,omitempty"`
	RabbitmqType *string `json:"type,omitempty"`
	State        *string `json:"state,omitempty"`
	Process      *int32  `json:"process,omitempty"`
	Schedule     *string `json:"schedule,omitempty"`
	Started      *bool   `json:"started,omitempty"`
	CreateTime   *string `json:"createTime,omitempty"`
	StartTime    *string `json:"startTime,omitempty"`
	EndTime      *string `json:"endTime,omitempty"`
}
