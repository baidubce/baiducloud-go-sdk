package aihc

type MetricBasedScaleConf struct {
	Enable           *bool            `json:"enable,omitempty"`
	MinInstances     *int32           `json:"minInstances,omitempty"`
	MaxInstances     *int32           `json:"maxInstances,omitempty"`
	ScaleIndicators  *ScaleIndicators `json:"scaleIndicators,omitempty"`
	ScaleOutDuration *int32           `json:"scaleOutDuration,omitempty"`
	ScaleInDuration  *int32           `json:"scaleInDuration,omitempty"`
}
