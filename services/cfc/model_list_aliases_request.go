package cfc

type ListAliasesRequest struct {
	FunctionName    *string `json:"-"`
	FunctionVersion *string `json:"-"`
	Marker          *int32  `json:"-"`
	MaxItems        *int32  `json:"-"`
}
