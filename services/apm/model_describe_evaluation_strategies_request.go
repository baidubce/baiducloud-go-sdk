package apm

type DescribeEvaluationStrategiesRequest struct {
	Name       *string                           `json:"name,omitempty"`
	Datasource *ListEvalStrategyDatasourceFilter `json:"datasource,omitempty"`
	OrderBy    *string                           `json:"orderBy,omitempty"`
	Order      *string                           `json:"order,omitempty"`
	PageNo     *int32                            `json:"pageNo,omitempty"`
	PageSize   *int32                            `json:"pageSize,omitempty"`
}
