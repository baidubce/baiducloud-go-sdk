package rabbitmq

type CreateClusterRequest struct {
	Name         *string        `json:"name,omitempty"`
	Description  *string        `json:"description,omitempty"`
	Mode         *string        `json:"mode,omitempty"`
	RabbitmqType *string        `json:"type,omitempty"`
	Provisioned  *interface{}   `json:"provisioned,omitempty"`
	Tags         []*interface{} `json:"tags,omitempty"`
	TagsTagKey   *string        `json:"tags[].tagKey,omitempty"`
	TagsTagValue *string        `json:"tags[].tagValue,omitempty"`
}
