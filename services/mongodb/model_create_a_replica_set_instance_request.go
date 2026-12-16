package mongodb

type CreateAReplicaSetInstanceRequest struct {
	ClientToken              *string      `json:"-"`
	Billing                  *Billing     `json:"billing,omitempty"`
	PurchaseCount            *int32       `json:"purchaseCount,omitempty"`
	DbInstanceName           *string      `json:"dbInstanceName,omitempty"`
	StorageEngine            *string      `json:"storageEngine,omitempty"`
	EngineVersion            *string      `json:"engineVersion,omitempty"`
	DbInstanceType           *string      `json:"dbInstanceType,omitempty"`
	DbInstanceCpuCount       *int32       `json:"dbInstanceCpuCount,omitempty"`
	DbInstanceMemoryCapacity *int32       `json:"dbInstanceMemoryCapacity,omitempty"`
	DbInstanceStorage        *int32       `json:"dbInstanceStorage,omitempty"`
	AccountPassword          *string      `json:"accountPassword,omitempty"`
	DbInstanceStorageType    *string      `json:"dbInstanceStorageType,omitempty"`
	VotingMemberNum          *int32       `json:"votingMemberNum,omitempty"`
	ReadonlyNodeNum          *int32       `json:"readonlyNodeNum,omitempty"`
	SrcDbInstanceId          *string      `json:"srcDbInstanceId,omitempty"`
	BackupId                 *string      `json:"backupId,omitempty"`
	VpcId                    *string      `json:"vpcId,omitempty"`
	Subnets                  *SubnetModel `json:"subnets,omitempty"`
	RestoreTime              *string      `json:"restoreTime,omitempty"`
	ResGroupId               *string      `json:"resGroupId,omitempty"`
	Tags                     *TagModel    `json:"tags,omitempty"`
}
