package apm

type DescribeEvaluatorsRequest struct {
	Name       *string   `json:"name,omitempty"`
	Source     *string   `json:"source,omitempty"`
	Tag        *string   `json:"tag,omitempty"`
	Granules   []*string `json:"granules,omitempty"`
	SkillIds   []*string `json:"skillIds,omitempty"`
	Method     *string   `json:"method,omitempty"`
	ScoreTypes *string   `json:"scoreTypes,omitempty"`
	OrderBy    *string   `json:"orderBy,omitempty"`
	Order      *string   `json:"order,omitempty"`
	PageNo     *int32    `json:"pageNo,omitempty"`
	PageSize   *int32    `json:"pageSize,omitempty"`
}
