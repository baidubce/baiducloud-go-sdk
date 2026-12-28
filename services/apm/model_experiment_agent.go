package apm

type ExperimentAgent struct {
	Id      *string      `json:"id,omitempty"`
	Method  *string      `json:"method,omitempty"`
	Headers *interface{} `json:"headers,omitempty"`
	Body    *string      `json:"body,omitempty"`
}
