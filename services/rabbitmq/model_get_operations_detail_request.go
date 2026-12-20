package rabbitmq

type GetOperationsDetailRequest struct {
	ClusterId   *string `json:"-"`
	ActionId    *string `json:"-"`
	OperationId *string `json:"-"`
}
