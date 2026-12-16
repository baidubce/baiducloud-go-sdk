package mongodb

type QueryInstanceListRequest struct {
	Marker         *string `json:"-"`
	MaxKeys        *int32  `json:"-"`
	EngineVersion  *string `json:"-"`
	StorageEngine  *string `json:"-"`
	DbInstanceType *string `json:"-"`
	Ip             *string `json:"-"`
}
