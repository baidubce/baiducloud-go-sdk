package rds

type InitiateAMajorVersionUpgradeApiRequest struct {
	InstanceId         *string `json:"-"`
	TargetMajorVersion *string `json:"targetMajorVersion,omitempty"`
	EffectiveTime      *string `json:"effectiveTime,omitempty"`
}
