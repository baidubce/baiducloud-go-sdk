package apm

type AgentTimeSeries struct {
	Metric     *string            `json:"metric,omitempty"`
	Dimensions []*MetricDimension `json:"dimensions,omitempty"`
	Data       [][]float64        `json:"data,omitempty"`
}
