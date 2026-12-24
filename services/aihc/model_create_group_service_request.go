package aihc

type CreateGroupServiceRequest struct {
	ClientToken  *string             `json:"-"`
	GroupName    *string             `json:"groupName,omitempty"`
	AiGateway    *GroupAiGatewayConf `json:"aiGateway,omitempty"`
	Roles        []*GroupRoleConf    `json:"roles,omitempty"`
	LlmScheduler *LlmSchedulerConf   `json:"llmScheduler,omitempty"`
	Description  *string             `json:"description,omitempty"`
	PublicModel  *PublicModelConf    `json:"publicModel,omitempty"`
}
