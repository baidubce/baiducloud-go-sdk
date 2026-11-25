package rds

type DeleteReadOnlyGroupRequest struct {
	SourceAppId *string `json:"-"`
	RoGroupId   *string `json:"-"`
}
