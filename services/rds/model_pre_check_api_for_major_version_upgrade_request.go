package rds

type PreCheckApiForMajorVersionUpgradeRequest struct {
	InstanceId *string `json:"-"`
	CheckType  *string `json:"-"`
}
