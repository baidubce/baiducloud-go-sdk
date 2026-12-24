package aihc

type DescribeGroupServicesRequest struct {
	Description *string `json:"-"`
	PageNumber  *int32  `json:"pageNumber,omitempty"`
	PageSize    *int32  `json:"pageSize,omitempty"`
	Keyword     *string `json:"keyword,omitempty"`
	OrderBy     *string `json:"orderBy,omitempty"`
	Order       *string `json:"order,omitempty"`
}
