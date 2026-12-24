package aihc

type HPAConf struct {
	TimeBased   *TimeBasedScaleConf   `json:"timeBased,omitempty"`
	MetricBased *MetricBasedScaleConf `json:"metricBased,omitempty"`
}
