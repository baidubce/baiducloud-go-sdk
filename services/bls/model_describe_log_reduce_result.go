package bls

type DescribeLogReduceResult struct {
	Status    *string          `json:"status,omitempty"`
	Taken     *int64           `json:"taken,omitempty"`
	Task      *LogPatternTask  `json:"task,omitempty"`
	Patterns  []*PatternResult `json:"patterns,omitempty"`
	Profiling *ReduceProfiling `json:"profiling,omitempty"`
	ErrorCode *string          `json:"errorCode,omitempty"`
	ErrorMsg  *string          `json:"errorMsg,omitempty"`
}
