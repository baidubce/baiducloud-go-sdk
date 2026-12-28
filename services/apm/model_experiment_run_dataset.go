package apm

type ExperimentRunDataset struct {
	Id          *string `json:"id,omitempty"`
	Name        *string `json:"name,omitempty"`
	RecordCount *int64  `json:"recordCount,omitempty"`
}
