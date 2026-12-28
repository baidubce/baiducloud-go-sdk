package apm

type DescribeEvaluationLLMApisRequest struct {
	Name      *string `json:"name,omitempty"`
	Source    *string `json:"source,omitempty"`
	ModelName *string `json:"modelName,omitempty"`
	OrderBy   *string `json:"orderBy,omitempty"`
	Order     *string `json:"order,omitempty"`
	PageNo    *int32  `json:"pageNo,omitempty"`
	PageSize  *int32  `json:"pageSize,omitempty"`
}
