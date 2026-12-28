package apm

type CreateScoreConfigRequest struct {
	Name        *string   `json:"name,omitempty"`
	DataType    *string   `json:"dataType,omitempty"`
	EnumValues  []*string `json:"enumValues,omitempty"`
	MultiSelect *bool     `json:"multiSelect,omitempty"`
	Min         *float64  `json:"min,omitempty"`
	Max         *float64  `json:"max,omitempty"`
	Description *string   `json:"description,omitempty"`
	Rule        *string   `json:"rule,omitempty"`
}
