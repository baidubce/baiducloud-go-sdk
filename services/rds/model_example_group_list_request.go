package rds

type ExampleGroupListRequest struct {
	Manner           *string `json:"-"`
	Order            *string `json:"-"`
	OrderBy          *string `json:"-"`
	PageNo           *int32  `json:"-"`
	PageSize         *int32  `json:"-"`
	FilterMapStr     *string `json:"-"`
	DaysToExpiration *string `json:"-"`
}
