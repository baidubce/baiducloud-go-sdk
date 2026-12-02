package bls

type ResultSet struct {
	QueryType   *string              `json:"queryType,omitempty"`
	Columns     []*string            `json:"columns,omitempty"`
	ColumnTypes []*string            `json:"columnTypes,omitempty"`
	Rows        [][]interface{}      `json:"rows,omitempty"`
	LogRecords  []*LogRecordInfo     `json:"logRecords,omitempty"`
	Tags        []*map[string]string `json:"tags,omitempty"`
	Total       *int64               `json:"total,omitempty"`
	NotAccurate *bool                `json:"notAccurate,omitempty"`
	HasLimit    *bool                `json:"hasLimit,omitempty"`
	Incomplete  *bool                `json:"incomplete,omitempty"`
	SampleRate  *float64             `json:"sampleRate,omitempty"`
}
