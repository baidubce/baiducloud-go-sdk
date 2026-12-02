package bls

type Statistics struct {
	ExecutionTimeInMs *int64       `json:"executionTimeInMs,omitempty"`
	ScanCount         *int64       `json:"scanCount,omitempty"`
	ScanBytes         *int64       `json:"scanBytes,omitempty"`
	Histogram         *interface{} `json:"histogram,omitempty"`
}
