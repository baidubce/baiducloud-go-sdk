package cfc

type DeleteAliasRequest struct {
	FunctionName *string `json:"-"`
	AliasName    *string `json:"-"`
}
