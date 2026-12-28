package apm

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeAnnotationQueueResponse struct {
	bce.BaseResponse
	Success                      *bool                       `json:"success,omitempty"`
	Code                         *string                     `json:"code,omitempty"`
	Message                      *string                     `json:"message,omitempty"`
	RequestId                    *string                     `json:"requestId,omitempty"`
	QueueId                      *string                     `json:"queueId,omitempty"`
	Name                         *string                     `json:"name,omitempty"`
	Description                  *string                     `json:"description,omitempty"`
	ScoreConfigIds               []*string                   `json:"scoreConfigIds,omitempty"`
	RequiredScoreConfigIds       []*string                   `json:"requiredScoreConfigIds,omitempty"`
	ReasonEnabledScoreConfigIds  []*string                   `json:"reasonEnabledScoreConfigIds,omitempty"`
	ReasonRequiredScoreConfigIds []*string                   `json:"reasonRequiredScoreConfigIds,omitempty"`
	PendingCount                 *int32                      `json:"pendingCount,omitempty"`
	CompletedCount               *int32                      `json:"completedCount,omitempty"`
	NormalizedScoreAvg           *float64                    `json:"normalizedScoreAvg,omitempty"`
	ScoreConfigStatistics        []*AnnotationScoreStatistic `json:"scoreConfigStatistics,omitempty"`
}
