package mongodb

type CreateShardSetInstanceRequest struct {
	ClientToken          *string        `json:"-"`
	Billing              *Billing       `json:"billing,omitempty"`
	PurchaseCount        *int32         `json:"purchaseCount,omitempty"`
	DbInstanceName       *string        `json:"dbInstanceName,omitempty"`
	StorageEngine        *string        `json:"storageEngine,omitempty"`
	EngineVersion        *string        `json:"engineVersion,omitempty"`
	DbInstanceType       *string        `json:"dbInstanceType,omitempty"`
	MongosCount          *int32         `json:"mongosCount,omitempty"`
	MongosCpuCount       *int32         `json:"mongosCpuCount,omitempty"`
	MongosMemoryCapacity *int32         `json:"mongosMemoryCapacity,omitempty"`
	ShardCount           *int32         `json:"shardCount,omitempty"`
	ShardCpuCount        *int32         `json:"shardCpuCount,omitempty"`
	ShardMemoryCapacity  *int32         `json:"shardMemoryCapacity,omitempty"`
	ShardStorage         *int32         `json:"shardStorage,omitempty"`
	ShardStorageType     *string        `json:"shardStorageType,omitempty"`
	AccountPassword      *string        `json:"accountPassword,omitempty"`
	SrcDbInstanceId      *string        `json:"srcDbInstanceId,omitempty"`
	BackupId             *string        `json:"backupId,omitempty"`
	VpcId                *string        `json:"vpcId,omitempty"`
	Subnets              []*SubnetModel `json:"subnets,omitempty"`
	RestoreTime          *string        `json:"restoreTime,omitempty"`
	ResGroupId           *string        `json:"resGroupId,omitempty"`
	Tags                 []*TagModel    `json:"tags,omitempty"`
}
