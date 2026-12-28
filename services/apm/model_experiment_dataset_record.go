package apm

type ExperimentDatasetRecord struct {
	Id               *string      `json:"id,omitempty"`
	Data             *interface{} `json:"data,omitempty"`
	CreatedTimestamp *string      `json:"createdTimestamp,omitempty"`
}
