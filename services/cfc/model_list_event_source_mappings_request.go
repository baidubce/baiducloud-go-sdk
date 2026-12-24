package cfc

type ListEventSourceMappingsRequest struct {
	FunctionName *string `json:"-"`
	Marker       *string `json:"-"`
	MaxItems     *int32  `json:"-"`
}
