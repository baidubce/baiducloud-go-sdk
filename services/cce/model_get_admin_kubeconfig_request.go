package cce

type GetAdminKubeconfigRequest struct {
	ClusterID *string `json:"-"`
	Type      *string `json:"-"`
}
