package apm

type UpdateExperimentRunRequest struct {
	Id         *string                         `json:"id,omitempty"`
	State      *string                         `json:"state,omitempty"`
	Reason     *string                         `json:"reason,omitempty"`
	Statistics *ExperimentRunStatisticsRequest `json:"statistics,omitempty"`
}
