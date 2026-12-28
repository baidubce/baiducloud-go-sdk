package apm

type DeleteAnnotationQueueItemsRequest struct {
	QueueId *string   `json:"queueId,omitempty"`
	ItemIds []*string `json:"itemIds,omitempty"`
}
