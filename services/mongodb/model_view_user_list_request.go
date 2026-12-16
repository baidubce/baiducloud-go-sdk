package mongodb

type ViewUserListRequest struct {
	InstanceId *string `json:"-"`
	Marker     *string `json:"-"`
	MaxKeys    *int32  `json:"-"`
}
