package bls

type ListPipelineResult struct {
	Pipelines  []*Pipeline `json:"pipelines,omitempty"`
	Order      *string     `json:"order,omitempty"`
	OrderBy    *string     `json:"orderBy,omitempty"`
	PageNo     *int32      `json:"pageNo,omitempty"`
	PageSize   *int32      `json:"pageSize,omitempty"`
	TotalCount *int32      `json:"totalCount,omitempty"`
}
