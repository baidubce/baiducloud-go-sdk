package cfc

type ListVersionsByFunctionRequest struct {
	FunctionName *string `json:"-"`
	Marker       *string `json:"-"`
	MaxItems     *int32  `json:"-"`
}
