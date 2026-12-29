package cce

type ClusterStatus struct {
	ClusterBLB   *BLB    `json:"clusterBLB,omitempty"`
	ClusterPhase *string `json:"clusterPhase,omitempty"`
	NodeNum      *int32  `json:"nodeNum,omitempty"`
}
