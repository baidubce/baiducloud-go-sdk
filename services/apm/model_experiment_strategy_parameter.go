package apm

type ExperimentStrategyParameter struct {
	Name      *string   `json:"name,omitempty"`
	ValueType *string   `json:"valueType,omitempty"`
	Values    []*string `json:"values,omitempty"`
	Mapping   *string   `json:"mapping,omitempty"`
}
