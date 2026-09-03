package cfc

type GetFunctionConfigurationRequest struct {
	FunctionName *string `json:"-"`
	Qualifier    *string `json:"-"`
}
