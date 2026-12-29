package cce

type UpgradeAddonRequest struct {
	ClusterID     *string `json:"-"`
	Name          *string `json:"name,omitempty"`
	TargetVersion *string `json:"targetVersion,omitempty"`
	InstanceName  *string `json:"instanceName,omitempty"`
	Params        *string `json:"params,omitempty"`
}
