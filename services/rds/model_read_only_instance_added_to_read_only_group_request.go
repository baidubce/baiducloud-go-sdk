package rds

type ReadOnlyInstanceAddedToReadOnlyGroupRequest struct {
	SourceAppId     *string    `json:"-"`
	RoGroupId       *string    `json:"-"`
	ReadReplicaList []*AppList `json:"readReplicaList,omitempty"`
}
