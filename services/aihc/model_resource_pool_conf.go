package aihc

type ResourcePoolConf struct {
	ResourcePoolId   *string `json:"resourcePoolId,omitempty"`
	QueueName        *string `json:"queueName,omitempty"`
	ResourcePoolType *string `json:"resourcePoolType,omitempty"`
	ResourcePoolName *string `json:"resourcePoolName,omitempty"`
}
