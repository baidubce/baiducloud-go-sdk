package rds

type ReadOnlyInstanceLeavesReadOnlyGroupRequest struct {
	SourceAppId     *string   `json:"-"`
	RoGroupId       *string   `json:"-"`
	ReadReplicaList []*string `json:"readReplicaList,omitempty"`
}
