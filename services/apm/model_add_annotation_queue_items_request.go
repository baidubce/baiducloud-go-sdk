package apm

type AddAnnotationQueueItemsRequest struct {
	QueueId    *string            `json:"queueId,omitempty"`
	ObjectType *string            `json:"objectType,omitempty"`
	Items      []*AnnotationTrace `json:"items,omitempty"`
}
