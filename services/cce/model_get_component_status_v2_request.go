package cce

type GetComponentStatusV2Request struct {
	ClusterID *string `json:"-"`
	Addons    *string `json:"-"`
}
