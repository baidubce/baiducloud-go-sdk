package aihc

type ServiceGroupBrief struct {
	Id                  *string `json:"id,omitempty"`
	GroupName           *string `json:"groupName,omitempty"`
	ResourcePoolId      *string `json:"resourcePoolId,omitempty"`
	ResourcePoolType    *string `json:"resourcePoolType,omitempty"`
	Creator             *string `json:"creator,omitempty"`
	CreatedAt           *int32  `json:"createdAt,omitempty"`
	UpdatedAt           *int32  `json:"updatedAt,omitempty"`
	Description         *string `json:"description,omitempty"`
	TrafficStrategyId   *string `json:"trafficStrategyId,omitempty"`
	TrafficStrategyPort *int32  `json:"trafficStrategyPort,omitempty"`
}
