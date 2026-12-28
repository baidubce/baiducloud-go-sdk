package apm

type EvaluationStrategy struct {
	Id               *string                 `json:"id,omitempty"`
	Name             *string                 `json:"name,omitempty"`
	Description      *string                 `json:"description,omitempty"`
	CreatedTimestamp *string                 `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string                 `json:"updatedTimestamp,omitempty"`
	RunningRunCount  *int32                  `json:"runningRunCount,omitempty"`
	RunningRuns      []*EvalRunBrief         `json:"runningRuns,omitempty"`
	Datasource       *EvalDatasource         `json:"datasource,omitempty"`
	Evaluators       []*EvalEvaluatorBinding `json:"evaluators,omitempty"`
}
