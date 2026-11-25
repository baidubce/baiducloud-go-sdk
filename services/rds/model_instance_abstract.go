package rds

type InstanceAbstract struct {
	InstanceId         *string   `json:"instanceId,omitempty"`
	InstanceName       *string   `json:"instanceName,omitempty"`
	Engine             *string   `json:"engine,omitempty"`
	EngineVersion      *string   `json:"engineVersion,omitempty"`
	CharacterSetName   *string   `json:"characterSetName,omitempty"`
	VolumeCapacity     *int32    `json:"volumeCapacity,omitempty"`
	MemoryCapacity     *float64  `json:"memoryCapacity,omitempty"`
	UsedStorage        *float64  `json:"usedStorage,omitempty"`
	InstanceStatus     *string   `json:"instanceStatus,omitempty"`
	InstanceCreateTime *string   `json:"instanceCreateTime,omitempty"`
	InstanceExpireTime *string   `json:"instanceExpireTime,omitempty"`
	InstanceType       *string   `json:"instanceType,omitempty"`
	ZoneNames          []*string `json:"zoneNames,omitempty"`
	PaymentTiming      *string   `json:"paymentTiming,omitempty"`
}
