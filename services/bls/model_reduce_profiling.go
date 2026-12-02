package bls

type ReduceProfiling struct {
	TakenMillis        *int64              `json:"takenMillis,omitempty"`
	FetchMillis        *int64              `json:"fetchMillis,omitempty"`
	ReduceMillis       *int64              `json:"reduceMillis,omitempty"`
	TrainRows          *int64              `json:"trainRows,omitempty"`
	AnalyzedRows       *int64              `json:"analyzedRows,omitempty"`
	MatchedRows        *int64              `json:"matchedRows,omitempty"`
	MatchedRatio       *float64            `json:"matchedRatio,omitempty"`
	ClusterCount       *int32              `json:"clusterCount,omitempty"`
	PatternCount       *int32              `json:"patternCount,omitempty"`
	Truncated          *bool               `json:"truncated,omitempty"`
	SimTh              *float64            `json:"simTh,omitempty"`
	HistIntervalMillis *int64              `json:"histIntervalMillis,omitempty"`
	Sections           []*ProfilingSection `json:"sections,omitempty"`
}
