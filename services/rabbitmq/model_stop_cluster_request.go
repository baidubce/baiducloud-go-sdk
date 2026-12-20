package rabbitmq

type StopClusterRequest struct {
	ClusterId *string `json:"-"`
}
