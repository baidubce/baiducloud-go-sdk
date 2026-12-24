package aihc

type ScaleIndicators struct {
	DefaultIndicators *map[string]int32   `json:"defaultIndicators,omitempty"`
	CustomIndicators  *map[string]float32 `json:"customIndicators,omitempty"`
}
