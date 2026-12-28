package apm

type DescribeExperimentRunsRequest struct {
	ExperimentStrategyId *string   `json:"experimentStrategyId,omitempty"`
	ExecuteType          *string   `json:"executeType,omitempty"`
	DatasetId            *string   `json:"datasetId,omitempty"`
	State                *string   `json:"state,omitempty"`
	Name                 *string   `json:"name,omitempty"`
	EvaluatorId          *string   `json:"evaluatorId,omitempty"`
	TargetLlmId          *string   `json:"targetLlmId,omitempty"`
	TargetAgentId        *string   `json:"targetAgentId,omitempty"`
	Ids                  []*string `json:"ids,omitempty"`
	BeginTimestamp       *string   `json:"beginTimestamp,omitempty"`
	EndTimestamp         *string   `json:"endTimestamp,omitempty"`
	OrderBy              *string   `json:"orderBy,omitempty"`
	Order                *string   `json:"order,omitempty"`
	PageNo               *int32    `json:"pageNo,omitempty"`
	PageSize             *int32    `json:"pageSize,omitempty"`
}
