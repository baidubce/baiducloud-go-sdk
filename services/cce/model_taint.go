package cce

type Taint struct {
	Key       *string `json:"key,omitempty"`
	Value     *string `json:"value,omitempty"`
	Effect    *string `json:"effect,omitempty"`
	TimeAdded *string `json:"timeAdded,omitempty"`
}
