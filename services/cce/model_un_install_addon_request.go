package cce

type UnInstallAddonRequest struct {
	ClusterID    *string `json:"-"`
	Name         *string `json:"name,omitempty"`
	InstanceName *string `json:"instanceName,omitempty"`
}
