package bls

type AnalyzeTimestampV3Request struct {
	TimestampKey *string `json:"timestampKey,omitempty"`
	DateFormat   *string `json:"dateFormat,omitempty"`
	SampleLog    *string `json:"sampleLog,omitempty"`
}
