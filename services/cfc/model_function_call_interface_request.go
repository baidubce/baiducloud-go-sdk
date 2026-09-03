package cfc

type FunctionCallInterfaceRequest struct {
	FunctionName   *string `json:"-"`
	InvocationType *string `json:"-"`
	LogType        *string `json:"-"`
	Qualifier      *string `json:"-"`
}
