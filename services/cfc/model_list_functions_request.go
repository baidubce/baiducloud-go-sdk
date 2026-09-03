package cfc

type ListFunctionsRequest struct {
	FunctionVersion *string `json:"-"`
	Marker          *int32  `json:"-"`
	MaxItems        *int32  `json:"-"`
}
