package bls

type Bucket struct {
	Key      *int64 `json:"key,omitempty"`
	DocCount *int64 `json:"doc_count,omitempty"`
	Start    *int64 `json:"start,omitempty"`
	End      *int64 `json:"end,omitempty"`
	Count    *int64 `json:"count,omitempty"`
}
