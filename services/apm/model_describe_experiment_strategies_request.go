package apm

type DescribeExperimentStrategiesRequest struct {
	Name               *string `json:"name,omitempty"`
	DatasetId          *string `json:"datasetId,omitempty"`
	EvaluationLlmApiId *string `json:"evaluationLlmApiId,omitempty"`
	OrderBy            *string `json:"orderBy,omitempty"`
	Order              *string `json:"order,omitempty"`
	PageNo             *int32  `json:"pageNo,omitempty"`
	PageSize           *int32  `json:"pageSize,omitempty"`
}
