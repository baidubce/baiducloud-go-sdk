package aihc

type DescribeServicesRequest struct {
	PageNumber  *int32  `json:"-"`
	PageSize    *int32  `json:"-"`
	OrderBy     *string `json:"-"`
	Order       *string `json:"-"`
	Keyword     *string `json:"-"`
	Description *string `json:"-"`
}
