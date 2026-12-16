package mongodb

type QueryBackupListRequest struct {
	DbInstanceId *string `json:"-"`
	Marker       *string `json:"-"`
	MaxKeys      *int32  `json:"-"`
}
