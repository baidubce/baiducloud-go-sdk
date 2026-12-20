package rabbitmq

type QueryTaskListRequest struct {
	ClusterId *string `json:"-"`
	Marker    *string `json:"-"`
	MaxKeys   *int32  `json:"-"`
	Name      *string `json:"-"`
}
