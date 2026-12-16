package mongodb

type DBInstanceModel struct {
	DbInstanceId             *string        `json:"dbInstanceId,omitempty"`
	ConnectionString         *string        `json:"connectionString,omitempty"`
	DbInstanceName           *string        `json:"dbInstanceName,omitempty"`
	PaymentTiming            *string        `json:"paymentTiming,omitempty"`
	DbInstanceCpuCount       *int32         `json:"dbInstanceCpuCount,omitempty"`
	DbInstanceMemoryCapacity *int32         `json:"dbInstanceMemoryCapacity,omitempty"`
	DbInstanceStorage        *int32         `json:"dbInstanceStorage,omitempty"`
	DbInstanceType           *string        `json:"dbInstanceType,omitempty"`
	DbInstanceStatus         *string        `json:"dbInstanceStatus,omitempty"`
	CreateTime               *string        `json:"createTime,omitempty"`
	ShardCount               *string        `json:"shardCount,omitempty"`
	EngineVersion            *string        `json:"engineVersion,omitempty"`
	StorageEngine            *string        `json:"storageEngine,omitempty"`
	MongosCount              *string        `json:"mongosCount,omitempty"`
	VotingMemberNum          *int32         `json:"votingMemberNum,omitempty"`
	ReadonlyNodeNum          *int32         `json:"readonlyNodeNum,omitempty"`
	VpcId                    *string        `json:"vpcId,omitempty"`
	Port                     *string        `json:"port,omitempty"`
	Subnets                  []*interface{} `json:"subnets,omitempty"`
	Tags                     []*interface{} `json:"tags,omitempty"`
}
