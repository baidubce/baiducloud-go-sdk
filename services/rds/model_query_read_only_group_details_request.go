package rds

type QueryReadOnlyGroupDetailsRequest struct {
	SourceAppId *string `json:"-"`
	RoGroupId   *string `json:"-"`
}
