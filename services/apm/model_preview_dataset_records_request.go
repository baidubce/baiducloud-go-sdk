package apm

type PreviewDatasetRecordsRequest struct {
	ServiceNames        []*string `json:"serviceNames,omitempty"`
	Query               *string   `json:"query,omitempty"`
	Granule             *string   `json:"granule,omitempty"`
	BeginTimestamp      *string   `json:"beginTimestamp,omitempty"`
	EndTimestamp        *string   `json:"endTimestamp,omitempty"`
	ColumnMapping       *Mapping  `json:"columnMapping,omitempty"`
	Limit               *int32    `json:"limit,omitempty"`
	TraceId             *string   `json:"traceId,omitempty"`
	TraceStartTimestamp *string   `json:"traceStartTimestamp,omitempty"`
}
