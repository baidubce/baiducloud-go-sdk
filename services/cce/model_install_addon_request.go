package cce

type InstallAddonRequest struct {
	ClusterID *string `json:"-"`
	Name      *string `json:"name,omitempty"`
	Params    *string `json:"params,omitempty"`
	Version   *string `json:"version,omitempty"`
}
