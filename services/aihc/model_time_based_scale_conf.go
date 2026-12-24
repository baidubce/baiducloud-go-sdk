package aihc

type TimeBasedScaleConf struct {
	Enable *bool                 `json:"enable,omitempty"`
	Items  []*TimeBasedScaleInfo `json:"items,omitempty"`
}
