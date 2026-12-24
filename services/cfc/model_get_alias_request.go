package cfc

type GetAliasRequest struct {
	FunctionName *string `json:"-"`
	AliasName    *string `json:"-"`
}
