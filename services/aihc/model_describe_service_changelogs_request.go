package aihc

type DescribeServiceChangelogsRequest struct {
	ServiceId  *string `json:"-"`
	ChangeType *int32  `json:"-"`
	Order      *string `json:"-"`
	OrderBy    *string `json:"-"`
	PageNumber *int32  `json:"-"`
	PageSize   *int32  `json:"-"`
}
