package apm

type UpdateExperimentRunStatisticsDeltaRequest struct {
	Id                 *string `json:"id,omitempty"`
	SuccessResultCount *int64  `json:"successResultCount,omitempty"`
	FailedResultCount  *int64  `json:"failedResultCount,omitempty"`
	InputTokenCount    *int64  `json:"inputTokenCount,omitempty"`
	OutputTokenCount   *int64  `json:"outputTokenCount,omitempty"`
}
