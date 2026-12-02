package bls

type CreateLogReduceRequest struct {
	Action        *string      `json:"-"`
	Project       *string      `json:"project,omitempty"`
	LogstoreName  *string      `json:"logstoreName,omitempty"`
	LogStreamName *string      `json:"logStreamName,omitempty"`
	Query         *string      `json:"query,omitempty"`
	SourceFields  []*string    `json:"sourceFields,omitempty"`
	AggFields     []*string    `json:"aggFields,omitempty"`
	From          *string      `json:"from,omitempty"`
	To            *string      `json:"to,omitempty"`
	Params        *interface{} `json:"params,omitempty"`
}
