package cce

type DeleteClusterRequest struct {
	ClusterID         *string `json:"-"`
	DeleteResource    *bool   `json:"-"`
	DeleteCDSSnapshot *bool   `json:"-"`
	MoveOut           *bool   `json:"-"`
}
