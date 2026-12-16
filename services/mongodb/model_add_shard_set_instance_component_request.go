package mongodb

type AddShardSetInstanceComponentRequest struct {
	DbInstanceId       *string `json:"-"`
	ClientToken        *string `json:"-"`
	NodeCpuCount       *int32  `json:"nodeCpuCount,omitempty"`
	NodeMemoryCapacity *int32  `json:"nodeMemoryCapacity,omitempty"`
	NodeStorage        *int32  `json:"nodeStorage,omitempty"`
	NodeType           *string `json:"nodeType,omitempty"`
	PurchaseCount      *int32  `json:"purchaseCount,omitempty"`
}
