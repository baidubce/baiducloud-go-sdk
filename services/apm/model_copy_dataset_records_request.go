package apm

type CopyDatasetRecordsRequest struct {
	SourceDatasetId  *string   `json:"sourceDatasetId,omitempty"`
	TargetDatasetIds []*string `json:"targetDatasetIds,omitempty"`
	RecordIds        []*string `json:"recordIds,omitempty"`
	Query            *string   `json:"query,omitempty"`
}
