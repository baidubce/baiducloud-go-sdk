package apm

type DescribeAnnotationQueueItemsRequest struct {
	QueueId               *string                  `json:"queueId,omitempty"`
	Status                *string                  `json:"status,omitempty"`
	TraceIds              []*string                `json:"traceIds,omitempty"`
	Annotator             *string                  `json:"annotator,omitempty"`
	InputOutputKeyword    *string                  `json:"inputOutputKeyword,omitempty"`
	MinNormalizedScoreAvg *float64                 `json:"minNormalizedScoreAvg,omitempty"`
	MaxNormalizedScoreAvg *float64                 `json:"maxNormalizedScoreAvg,omitempty"`
	ScoreFilters          []*AnnotationScoreFilter `json:"scoreFilters,omitempty"`
	OrderBy               *string                  `json:"orderBy,omitempty"`
	Order                 *string                  `json:"order,omitempty"`
	PageNo                *int32                   `json:"pageNo,omitempty"`
	PageSize              *int32                   `json:"pageSize,omitempty"`
}
