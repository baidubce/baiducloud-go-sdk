package rabbitmq

type GetOperationRequest struct {
	ClusterId   *string `json:"-"`
	ActionId    *string `json:"-"`
	OperationId *string `json:"-"`
}
