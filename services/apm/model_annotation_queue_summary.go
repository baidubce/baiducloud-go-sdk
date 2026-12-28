package apm

type AnnotationQueueSummary struct {
	QueueId                      *string   `json:"queueId,omitempty"`
	Name                         *string   `json:"name,omitempty"`
	Description                  *string   `json:"description,omitempty"`
	ScoreConfigIds               []*string `json:"scoreConfigIds,omitempty"`
	RequiredScoreConfigIds       []*string `json:"requiredScoreConfigIds,omitempty"`
	ReasonEnabledScoreConfigIds  []*string `json:"reasonEnabledScoreConfigIds,omitempty"`
	ReasonRequiredScoreConfigIds []*string `json:"reasonRequiredScoreConfigIds,omitempty"`
	CompletedCount               *int32    `json:"completedCount,omitempty"`
	PendingCount                 *int32    `json:"pendingCount,omitempty"`
	UpdatedTimestamp             *string   `json:"updatedTimestamp,omitempty"`
}
