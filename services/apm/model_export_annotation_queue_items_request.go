package apm

type ExportAnnotationQueueItemsRequest struct {
	QueueId      *string   `json:"queueId,omitempty"`
	TraceIds     []*string `json:"traceIds,omitempty"`
	ExportFormat *string   `json:"exportFormat,omitempty"`
}
