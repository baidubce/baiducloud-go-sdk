package rabbitmq

type Provisioned struct {
	RabbitmqVersion     *string   `json:"rabbitmqVersion,omitempty"`
	VpcId               *string   `json:"vpcId,omitempty"`
	SubnetIds           []*string `json:"subnetIds,omitempty"`
	SecurityGroupIds    []*string `json:"securityGroupIds,omitempty"`
	NodeType            *string   `json:"nodeType,omitempty"`
	NumberOfBrokerNodes *int32    `json:"numberOfBrokerNodes,omitempty"`
	DeploySetEnabled    *bool     `json:"deploySetEnabled,omitempty"`
	StorageType         *string   `json:"storageType,omitempty"`
	StorageSize         *int32    `json:"storageSize,omitempty"`
	PublicAccessEnabled *bool     `json:"publicAccessEnabled,omitempty"`
	EncryptionInTransit []*string `json:"encryptionInTransit,omitempty"`
	AdminPassword       *string   `json:"adminPassword,omitempty"`
	Billing             *Billing  `json:"billing,omitempty"`
}
