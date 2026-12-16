package mongodb

type ChangeTheInstanceConfigurationOfTheReplicaSetRequest struct {
	DbInstanceId             *string `json:"-"`
	ClientToken              *string `json:"-"`
	DbInstanceCpuCount       *int32  `json:"dbInstanceCpuCount,omitempty"`
	DbInstanceMemoryCapacity *int32  `json:"dbInstanceMemoryCapacity,omitempty"`
	DbInstanceStorage        *int32  `json:"dbInstanceStorage,omitempty"`
	VotingMemberNum          *int32  `json:"votingMemberNum,omitempty"`
}
