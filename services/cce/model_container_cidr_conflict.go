package cce

type ContainerCIDRConflict struct {
	ConflictCluster  *ConflictCluster  `json:"conflictCluster,omitempty"`
	ConflictNodeCIDR *ConflictNodeCIDR `json:"conflictNodeCIDR,omitempty"`
	ConflictType     *string           `json:"conflictType,omitempty"`
	ConflictVPCRoute *ConflictVPCRoute `json:"conflictVPCRoute,omitempty"`
}
