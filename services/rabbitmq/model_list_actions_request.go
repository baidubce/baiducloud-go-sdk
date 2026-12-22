package rabbitmq

type ListActionsRequest struct {
	ClusterId *string `json:"-"`
	Marker    *string `json:"-"`
	MaxKeys   *int32  `json:"-"`
	Name      *string `json:"-"`
}
