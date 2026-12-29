package cce

type Cluster struct {
	Spec      *ClusterSpec   `json:"spec,omitempty"`
	Status    *ClusterStatus `json:"status,omitempty"`
	CreatedAt *string        `json:"createdAt,omitempty"`
	UpdatedAt *string        `json:"updatedAt,omitempty"`
}
