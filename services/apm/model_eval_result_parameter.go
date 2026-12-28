package apm

type EvalResultParameter struct {
	Name      *string   `json:"name,omitempty"`
	ValueType *string   `json:"valueType,omitempty"`
	Mapping   *string   `json:"mapping,omitempty"`
	Values    []*string `json:"values,omitempty"`
}
