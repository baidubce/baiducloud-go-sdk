package apm

type DescribeEvaluatorTagsRequest struct {
	Name          *string `json:"name,omitempty"`
	EvaluatorName *string `json:"evaluatorName,omitempty"`
	Source        *string `json:"source,omitempty"`
	PageNo        *int32  `json:"pageNo,omitempty"`
	PageSize      *int32  `json:"pageSize,omitempty"`
}
