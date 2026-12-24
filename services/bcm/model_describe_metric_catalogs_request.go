package bcm

type DescribeMetricCatalogsRequest struct {
	Locale              *string         `json:"-"`
	Scope               *string         `json:"scope,omitempty"`
	ResourceType        *string         `json:"resourceType,omitempty"`
	Catalog             *string         `json:"catalog,omitempty"`
	Filters             []*MetricFilter `json:"filters,omitempty"`
	IncludingDimensions []*string       `json:"includingDimensions,omitempty"`
	ExcludingDimensions []*string       `json:"excludingDimensions,omitempty"`
}
