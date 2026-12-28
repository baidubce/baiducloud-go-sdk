package apm

type ExperimentScoreDelta struct {
	Id    *string  `json:"id,omitempty"`
	Delta *float64 `json:"delta,omitempty"`
	Op    *string  `json:"op,omitempty"`
}
