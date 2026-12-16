package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryInstanceDetailsResponse struct {
	bce.BaseResponse
	DbInstanceId                   *string                 `json:"dbInstanceId,omitempty"`
	DbInstanceName                 *string                 `json:"dbInstanceName,omitempty"`
	ConnectionString               *string                 `json:"connectionString,omitempty"`
	Port                           *string                 `json:"port,omitempty"`
	EngineVersion                  *string                 `json:"engineVersion,omitempty"`
	StorageEngine                  *string                 `json:"storageEngine,omitempty"`
	DbInstanceCpuCount             *int32                  `json:"dbInstanceCpuCount,omitempty"`
	DbInstanceMemoryCapacity       *int32                  `json:"dbInstanceMemoryCapacity,omitempty"`
	DbInstanceStorage              *int32                  `json:"dbInstanceStorage,omitempty"`
	DbInstanceStorageType          *string                 `json:"dbInstanceStorageType,omitempty"`
	DbInstanceType                 *string                 `json:"dbInstanceType,omitempty"`
	MongosCount                    *int32                  `json:"mongosCount,omitempty"`
	ShardCount                     *int32                  `json:"shardCount,omitempty"`
	MongosList                     *map[string]interface{} `json:"mongosList,omitempty"`
	ShardList                      *map[string]interface{} `json:"shardList,omitempty"`
	VotingMemberNum                *int32                  `json:"votingMemberNum,omitempty"`
	ReadonlyNodeNum                *int32                  `json:"readonlyNodeNum,omitempty"`
	DbInstanceStatus               *string                 `json:"dbInstanceStatus,omitempty"`
	CreateTime                     *string                 `json:"createTime,omitempty"`
	ExpireTime                     *string                 `json:"expireTime,omitempty"`
	VpcId                          *string                 `json:"vpcId,omitempty"`
	PublicConnectionString         *string                 `json:"publicConnectionString,omitempty"`
	PublicReadonlyConnectionString *string                 `json:"publicReadonlyConnectionString,omitempty"`
	ReadOnlyNodeConnectionString   *string                 `json:"readOnlyNodeConnectionString,omitempty"`
	PaymentTiming                  *string                 `json:"paymentTiming,omitempty"`
	LogServiceStatus               *LogServiceModel        `json:"logServiceStatus,omitempty"`
	Members                        *Member                 `json:"members,omitempty"`
	Subnets                        *SubnetModel            `json:"subnets,omitempty"`
	Tags                           *TagModel               `json:"tags,omitempty"`
}
