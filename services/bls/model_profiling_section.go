package bls

type ProfilingSection struct {
	Name          *string  `json:"name,omitempty"`
	Count         *int64   `json:"count,omitempty"`
	TotalMillis   *float64 `json:"totalMillis,omitempty"`
	AverageMicros *float64 `json:"averageMicros,omitempty"`
	SharePct      *float64 `json:"sharePct,omitempty"`
}
