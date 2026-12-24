package aihc

type ServiceBriefInfo struct {
	Id               *string        `json:"id,omitempty"`
	Name             *string        `json:"name,omitempty"`
	ResourcePoolId   *string        `json:"resourcePoolId,omitempty"`
	ResourcePoolName *string        `json:"resourcePoolName,omitempty"`
	QueueName        *string        `json:"queueName,omitempty"`
	Region           *string        `json:"region,omitempty"`
	PublicAccess     *bool          `json:"publicAccess,omitempty"`
	Creator          *string        `json:"creator,omitempty"`
	NetworkType      *string        `json:"networkType,omitempty"`
	CreatedAt        *int32         `json:"createdAt,omitempty"`
	UpdatedAt        *int32         `json:"updatedAt,omitempty"`
	ResourcePoolType *string        `json:"resourcePoolType,omitempty"`
	WorkloadType     *string        `json:"workloadType,omitempty"`
	ResourceSpec     *ResourceSpec  `json:"resourceSpec,omitempty"`
	Hpa              *HPAConf       `json:"hpa,omitempty"`
	HasWebPort       *bool          `json:"hasWebPort,omitempty"`
	WebPort          *int32         `json:"webPort,omitempty"`
	WebDomain        *WebDomainConf `json:"webDomain,omitempty"`
	Description      *string        `json:"description,omitempty"`
}
