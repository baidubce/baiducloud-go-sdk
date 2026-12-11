package nds

type ListMirrorSessionsRequest struct {
	SourceType *string `json:"-"`
	Marker     *string `json:"-"`
	MaxKeys    *int32  `json:"-"`
}
