package cfc

type GetAliasRequest struct {
	AliasName    *string `json:"-"`
	FunctionName *string `json:"-"`
}
