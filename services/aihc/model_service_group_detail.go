package aihc

type ServiceGroupDetail struct {
	ServiceGroupId        *string             `json:"serviceGroupId,omitempty"`
	GroupName             *string             `json:"groupName,omitempty"`
	ResourcePool          *ResourcePoolConf   `json:"resourcePool,omitempty"`
	AiGateway             *GroupAiGatewayConf `json:"aiGateway,omitempty"`
	Roles                 []*RoleBrief        `json:"roles,omitempty"`
	LlmScheduler          *LlmSchedulerConf   `json:"llmScheduler,omitempty"`
	LlmSchedulerInstances []*InsInfo          `json:"llmSchedulerInstances,omitempty"`
	PublicModel           *PublicModelConf    `json:"publicModel,omitempty"`
	Description           *string             `json:"description,omitempty"`
	Creator               *string             `json:"creator,omitempty"`
	CreatedAt             *int32              `json:"createdAt,omitempty"`
	UpdatedAt             *int32              `json:"updatedAt,omitempty"`
	TrafficStrategyId     *string             `json:"trafficStrategyId,omitempty"`
	TrafficStrategyPort   *int32              `json:"trafficStrategyPort,omitempty"`
}
