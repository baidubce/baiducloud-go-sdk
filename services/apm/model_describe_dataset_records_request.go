package apm

type DescribeDatasetRecordsRequest struct {
	Id     *string `json:"id,omitempty"`
	Query  *string `json:"query,omitempty"`
	Limit  *int32  `json:"limit,omitempty"`
	Marker *string `json:"marker,omitempty"`
}
