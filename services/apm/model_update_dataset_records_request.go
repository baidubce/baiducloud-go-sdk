package apm

type UpdateDatasetRecordsRequest struct {
	Id      *string          `json:"id,omitempty"`
	Records []*DatasetRecord `json:"records,omitempty"`
}
