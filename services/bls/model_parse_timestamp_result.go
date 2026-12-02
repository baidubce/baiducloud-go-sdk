package bls

type ParseTimestampResult struct {
	SrcTimestamp    *string `json:"srcTimestamp,omitempty"`
	ParsedTimestamp *string `json:"parsedTimestamp,omitempty"`
}
