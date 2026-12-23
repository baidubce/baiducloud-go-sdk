package rabbitmq

type CreateClusterRequest struct {
	Name         *string      `json:"name,omitempty"`
	Description  *string      `json:"description,omitempty"`
	Mode         *string      `json:"mode,omitempty"`
	RabbitmqType *string      `json:"type,omitempty"`
	Provisioned  *Provisioned `json:"provisioned,omitempty"`
	Tags         []*Tag       `json:"tags,omitempty"`
}
