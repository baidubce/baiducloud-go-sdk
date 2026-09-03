package cfc

type ListVersionsByFunctionRequest struct {
	FunctionName *string `json:"-"`
	Marker       *int32  `json:"-"`
	MaxItems     *int32  `json:"-"`
}
