package bls

type PatternResult struct {
	ModelId       *string     `json:"model_id,omitempty"`
	LabelConcat   *string     `json:"label_concat,omitempty"`
	PatternId     *string     `json:"pattern_id,omitempty"`
	Pattern       *string     `json:"pattern,omitempty"`
	PatternRegexp *string     `json:"pattern_regexp,omitempty"`
	DataSample    *string     `json:"data_sample,omitempty"`
	EventNum      *int64      `json:"event_num,omitempty"`
	EarliestTs    *int64      `json:"earliest_ts,omitempty"`
	LatestTs      *int64      `json:"latest_ts,omitempty"`
	Hist          []*Bucket   `json:"hist,omitempty"`
	VarSummary    *VarSummary `json:"var_summary,omitempty"`
}
