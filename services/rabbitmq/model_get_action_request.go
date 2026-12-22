package rabbitmq

type GetActionRequest struct {
	ClusterId *string `json:"-"`
	ActionId  *string `json:"-"`
}
