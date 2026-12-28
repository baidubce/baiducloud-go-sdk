package apm

type ExportDatasetRecordsRequest struct {
	Id           *string `json:"id,omitempty"`
	Query        *string `json:"query,omitempty"`
	ExportFormat *string `json:"exportFormat,omitempty"`
	ExportCount  *int32  `json:"exportCount,omitempty"`
}
