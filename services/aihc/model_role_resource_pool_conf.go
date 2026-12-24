package aihc

type RoleResourcePoolConf struct {
	QueueName        *string `json:"queueName,omitempty"`
	ResourcePoolId   *string `json:"resourcePoolId,omitempty"`
	ResourcePoolType *string `json:"resourcePoolType,omitempty"`
}
