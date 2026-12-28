package apm

type DescribeSkillsRequest struct {
	Name     *string   `json:"name,omitempty"`
	Ids      []*string `json:"ids,omitempty"`
	Source   *string   `json:"source,omitempty"`
	OrderBy  *string   `json:"orderBy,omitempty"`
	Order    *string   `json:"order,omitempty"`
	PageNo   *int32    `json:"pageNo,omitempty"`
	PageSize *int32    `json:"pageSize,omitempty"`
}
