package rabbitmq

type GetNodesByClusterRequest struct {
	ClusterId *string `json:"-"`
	Marker    *string `json:"-"`
	MaxKeys   *int32  `json:"-"`
	State     *string `json:"-"`
}
