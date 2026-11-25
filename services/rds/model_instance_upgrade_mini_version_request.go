package rds

type InstanceUpgradeMiniVersionRequest struct {
	InstanceId         *string `json:"-"`
	TargetMinorVersion *string `json:"targetMinorVersion,omitempty"`
	EffectiveTime      *string `json:"effectiveTime,omitempty"`
}
