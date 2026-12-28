package apm

type DescribeAnnotationQueuesRequest struct {
	QueueId        *string   `json:"queueId,omitempty"`
	Name           *string   `json:"name,omitempty"`
	ScoreConfigIds []*string `json:"scoreConfigIds,omitempty"`
	OrderBy        *string   `json:"orderBy,omitempty"`
	Order          *string   `json:"order,omitempty"`
	PageNo         *int32    `json:"pageNo,omitempty"`
	PageSize       *int32    `json:"pageSize,omitempty"`
}
