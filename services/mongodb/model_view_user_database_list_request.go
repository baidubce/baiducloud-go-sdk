package mongodb

type ViewUserDatabaseListRequest struct {
	InstanceId *string `json:"-"`
	Marker     *string `json:"-"`
	MaxKeys    *int32  `json:"-"`
}
