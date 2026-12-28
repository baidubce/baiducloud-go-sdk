package apm

type DescribeScoreConfigsRequest struct {
	Source   *string `json:"source,omitempty"`
	State    *string `json:"state,omitempty"`
	DataType *string `json:"dataType,omitempty"`
	Name     *string `json:"name,omitempty"`
	Keyword  *string `json:"keyword,omitempty"`
	OrderBy  *string `json:"orderBy,omitempty"`
	Order    *string `json:"order,omitempty"`
	PageNo   *int32  `json:"pageNo,omitempty"`
	PageSize *int32  `json:"pageSize,omitempty"`
}
