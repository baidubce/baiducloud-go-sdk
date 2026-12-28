package apm

type EvalParameterValue struct {
	Name      *string `json:"name,omitempty"`
	ValueType *string `json:"valueType,omitempty"`
	Mapping   *string `json:"mapping,omitempty"`
}
