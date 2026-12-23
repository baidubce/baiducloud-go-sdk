package rabbitmq

type ClusterDetail struct {
	ClusterId    *string          `json:"clusterId,omitempty"`
	ClusterSid   *string          `json:"clusterSid,omitempty"`
	Name         *string          `json:"name,omitempty"`
	Description  *string          `json:"description,omitempty"`
	AccountId    *string          `json:"accountId,omitempty"`
	Region       *string          `json:"region,omitempty"`
	RabbitmqType *string          `json:"type,omitempty"`
	Mode         *string          `json:"mode,omitempty"`
	State        *string          `json:"state,omitempty"`
	Provisioned  *ProvisionedInfo `json:"provisioned,omitempty"`
	Tags         []*Tag           `json:"tags,omitempty"`
	CreateTime   *string          `json:"createTime,omitempty"`
}
