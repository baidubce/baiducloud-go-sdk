package apm

type EvalScoreField struct {
	DataType    *string   `json:"dataType,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	EnumValues  []*string `json:"enumValues,omitempty"`
	MultiSelect *bool     `json:"multiSelect,omitempty"`
	Rule        *string   `json:"rule,omitempty"`
}
