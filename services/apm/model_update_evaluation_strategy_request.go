package apm

type UpdateEvaluationStrategyRequest struct {
	Id         *string     `json:"id,omitempty"`
	Datasource *Datasource `json:"datasource,omitempty"`
}
