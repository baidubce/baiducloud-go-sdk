package bls

type VarDistribution struct {
	Index       *int32               `json:"index,omitempty"`
	Name        *string              `json:"name,omitempty"`
	Kind        *string              `json:"kind,omitempty"`
	Cardinality *int32               `json:"cardinality,omitempty"`
	Truncated   *bool                `json:"truncated,omitempty"`
	Total       *int64               `json:"total,omitempty"`
	TopValues   []*string            `json:"top_values,omitempty"`
	TopCounts   []*int64             `json:"top_counts,omitempty"`
	Numeric     *NumericDistribution `json:"numeric,omitempty"`
}
