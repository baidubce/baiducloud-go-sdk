package apm

type EvalResultMetadata struct {
	SessionId       *string               `json:"sessionId,omitempty"`
	TraceId         *string               `json:"traceId,omitempty"`
	DatasetRecordId *string               `json:"datasetRecordId,omitempty"`
	Service         *string               `json:"service,omitempty"`
	DataSource      *EvalResultDataSource `json:"dataSource,omitempty"`
	DataTimestamp   *int64                `json:"dataTimestamp,omitempty"`
}
