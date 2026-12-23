package rabbitmq

type ProvisionedInfo struct {
	RabbitmqVersion     *string      `json:"rabbitmqVersion,omitempty"`
	VpcId               *string      `json:"vpcId,omitempty"`
	SubnetIds           []*string    `json:"subnetIds,omitempty"`
	ZoneNames           []*string    `json:"zoneNames,omitempty"`
	SecurityGroupIds    []*string    `json:"securityGroupIds,omitempty"`
	NodeType            *string      `json:"nodeType,omitempty"`
	NumberOfBrokerNodes *int32       `json:"numberOfBrokerNodes,omitempty"`
	DeploySetEnabled    *bool        `json:"deploySetEnabled,omitempty"`
	StorageType         *string      `json:"storageType,omitempty"`
	StorageSize         *int32       `json:"storageSize,omitempty"`
	PublicAccessEnabled *bool        `json:"publicAccessEnabled,omitempty"`
	AuthenticationModes []*string    `json:"authenticationModes,omitempty"`
	EncryptionInTransit []*string    `json:"encryptionInTransit,omitempty"`
	MessagingProtocols  []*string    `json:"messagingProtocols,omitempty"`
	Billing             *BillingInfo `json:"billing,omitempty"`
	AdminUsername       *string      `json:"adminUsername,omitempty"`
}
