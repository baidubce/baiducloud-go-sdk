package rabbitmq

type GetClusterNodesRequest struct {
	ClusterId *string `json:"-"`
	Marker    *string `json:"-"`
	MaxKeys   *int32  `json:"-"`
	State     *string `json:"-"`
}
