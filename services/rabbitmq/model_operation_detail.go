package rabbitmq

type OperationDetail struct {
	ActionId      *string           `json:"actionId,omitempty"`
	OperationId   *string           `json:"operationId,omitempty"`
	RabbitmqType  *string           `json:"type,omitempty"`
	State         *string           `json:"state,omitempty"`
	Process       *int32            `json:"process,omitempty"`
	Schedule      *string           `json:"schedule,omitempty"`
	Started       *bool             `json:"started,omitempty"`
	CreateTime    *string           `json:"createTime,omitempty"`
	StartTime     *string           `json:"startTime,omitempty"`
	EndTime       *string           `json:"endTime,omitempty"`
	Groups        []*OperationGroup `json:"groups,omitempty"`
	SourceContext *string           `json:"sourceContext,omitempty"`
	TargetContext *string           `json:"targetContext,omitempty"`
}
