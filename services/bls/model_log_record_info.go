package bls

type LogRecordInfo struct {
	RowId     *string `json:"@rowId,omitempty"`
	Timestamp *int64  `json:"timestamp,omitempty"`
	Stream    *string `json:"stream,omitempty"`
	Tags      []*Tag  `json:"tags,omitempty"`
	Offset    *int64  `json:"offset,omitempty"`
	Message   *string `json:"message,omitempty"`
}
