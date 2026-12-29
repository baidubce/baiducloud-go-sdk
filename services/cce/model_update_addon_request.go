package cce

type UpdateAddonRequest struct {
	ClusterID    *string `json:"-"`
	Name         *string `json:"name,omitempty"`
	InstanceName *string `json:"instanceName,omitempty"`
	Params       *string `json:"params,omitempty"`
}
