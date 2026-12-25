package cce

type ClusterIPCIDRConflict struct {
	ConflictContainerCIDR *ConflictContainerCIDR `json:"conflictContainerCIDR,omitempty"`
	ConflictNodeCIDR      *ConflictNodeCIDR      `json:"conflictNodeCIDR,omitempty"`
	ConflictType          *string                `json:"conflictType,omitempty"`
}
