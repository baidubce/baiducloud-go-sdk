package apm

type EvalOverviewStatistics struct {
	TotalCount         *int64   `json:"totalCount,omitempty"`
	SuccessCount       *int64   `json:"successCount,omitempty"`
	FailedCount        *int64   `json:"failedCount,omitempty"`
	SuccessRate        *float64 `json:"successRate,omitempty"`
	NormalizedScoreAvg *float64 `json:"normalizedScoreAvg,omitempty"`
	DurationMsAvg      *float64 `json:"durationMsAvg,omitempty"`
}
