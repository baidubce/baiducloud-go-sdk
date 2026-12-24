package cfc

type ListFunctionsRequest struct {
	FunctionVersion *string `json:"-"`
	Marker          *string `json:"-"`
	MaxItems        *int32  `json:"-"`
	Page            *int32  `json:"-"`
	PageSize        *int32  `json:"-"`
	SearchFN        *string `json:"-"`
	Runtime         *string `json:"-"`
	ServiceName     *string `json:"-"`
}
