package mongodb

type Array struct {
	Name               *string `json:"name,omitempty"`
	Value              *string `json:"value,omitempty"`
	Uuid               *string `json:"uuid,omitempty"`
	InstanceName       *string `json:"instanceName,omitempty"`
	InstanceId         *string `json:"instanceId,omitempty"`
	InstanceUuid       *string `json:"instanceUuid,omitempty"`
	Region             *string `json:"region,omitempty"`
	Zone               *string `json:"zone,omitempty"`
	Status             *string `json:"status,omitempty"`
	CreateTime         *string `json:"createTime,omitempty"`
	ApplyTime          *string `json:"applyTime,omitempty"`
	Deleted            *bool   `json:"deleted,omitempty"`
	DefaultValue       *string `json:"defaultValue,omitempty"`
	Candidates         *string `json:"candidates,omitempty"`
	NeedRestart        *bool   `json:"needRestart,omitempty"`
	Modifiable         *bool   `json:"modifiable,omitempty"`
	DescriptionChinese *string `json:"descriptionChinese,omitempty"`
	DescriptionEnglish *string `json:"descriptionEnglish,omitempty"`
}
