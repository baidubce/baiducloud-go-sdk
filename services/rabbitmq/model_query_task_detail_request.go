package rabbitmq

type QueryTaskDetailRequest struct {
	ClusterId *string `json:"-"`
	ActionId  *string `json:"-"`
}
