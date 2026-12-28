package apm

type DatasetRecord struct {
	Id             *string      `json:"id,omitempty"`
	Input          *interface{} `json:"input,omitempty"`
	ExpectedOutput *interface{} `json:"expectedOutput,omitempty"`
	Metadata       *interface{} `json:"metadata,omitempty"`
	Timestamp      *string      `json:"timestamp,omitempty"`
}
