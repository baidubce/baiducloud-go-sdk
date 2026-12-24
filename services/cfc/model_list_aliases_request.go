package cfc

type ListAliasesRequest struct {
	FunctionName    *string `json:"-"`
	FunctionVersion *string `json:"-"`
	Marker          *string `json:"-"`
	MaxItems        *int32  `json:"-"`
}
