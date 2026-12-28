package apm

type DeleteDatasetRecordsRequest struct {
	Id        *string   `json:"id,omitempty"`
	RecordIds []*string `json:"recordIds,omitempty"`
}
