package cce

type UpgradeInfo struct {
	AllowUpgrade *string `json:"allowUpgrade,omitempty"`
	NextVersion  *string `json:"nextVersion,omitempty"`
	Message      *string `json:"message,omitempty"`
}
