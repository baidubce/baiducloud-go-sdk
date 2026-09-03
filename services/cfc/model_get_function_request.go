package cfc

type GetFunctionRequest struct {
	FunctionName *string `json:"-"`
	Qualifier    *string `json:"-"`
}
