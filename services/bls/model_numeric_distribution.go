package bls

type NumericDistribution struct {
	Min          *float64   `json:"min,omitempty"`
	Max          *float64   `json:"max,omitempty"`
	Sum          *float64   `json:"sum,omitempty"`
	Count        *int64     `json:"count,omitempty"`
	Avg          *float64   `json:"avg,omitempty"`
	BucketEdges  []*float64 `json:"bucket_edges,omitempty"`
	BucketCounts []*int64   `json:"bucket_counts,omitempty"`
}
