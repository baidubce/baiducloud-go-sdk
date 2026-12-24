package cfc

type ListTriggersRequest struct {
	FunctionBrn *string `json:"-"`
	ScopeType   *string `json:"-"`
}
