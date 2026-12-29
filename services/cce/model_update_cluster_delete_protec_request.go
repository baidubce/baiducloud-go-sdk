package cce

type UpdateClusterDeleteProtecRequest struct {
	ClusterID    *string `json:"-"`
	ForbidDelete *bool   `json:"forbidDelete,omitempty"`
}
