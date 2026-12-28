package apm

type CreateDatasetRecordsRequest struct {
	DatasetIds []*string        `json:"datasetIds,omitempty"`
	Records    []*DatasetRecord `json:"records,omitempty"`
}
