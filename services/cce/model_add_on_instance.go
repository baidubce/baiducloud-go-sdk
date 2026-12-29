package cce

type AddOnInstance struct {
	Name             *string              `json:"name,omitempty"`
	InstalledVersion *string              `json:"installedVersion,omitempty"`
	Params           *string              `json:"params,omitempty"`
	Status           *AddonInstanceStatus `json:"status,omitempty"`
	UninstallInfo    *UninstallInfo       `json:"uninstallInfo,omitempty"`
	UpgradeInfo      *UpgradeInfo         `json:"upgradeInfo,omitempty"`
	UpdateInfo       *UpdateInfo          `json:"updateInfo,omitempty"`
}
