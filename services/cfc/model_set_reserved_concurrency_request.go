package cfc

type SetReservedConcurrencyRequest struct {
	FunctionName                 *string `json:"-"`
	ReservedConcurrentExecutions *int32  `json:"ReservedConcurrentExecutions,omitempty"`
}
