package mongodb

type ChangeShardInstanceConfigurationRequest struct {
	DbInstanceId       *string `json:"-"`
	NodeId             *string `json:"-"`
	ClientToken        *string `json:"-"`
	NodeCpuCount       *int32  `json:"nodeCpuCount,omitempty"`
	NodeMemoryCapacity *int32  `json:"nodeMemoryCapacity,omitempty"`
	NodeStorage        *int32  `json:"nodeStorage,omitempty"`
}
