package apm

type UpdateScoreConfigRequest struct {
	ScoreConfigId *string   `json:"scoreConfigId,omitempty"`
	State         *string   `json:"state,omitempty"`
	Name          *string   `json:"name,omitempty"`
	Description   *string   `json:"description,omitempty"`
	Rule          *string   `json:"rule,omitempty"`
	EnumValues    []*string `json:"enumValues,omitempty"`
	MultiSelect   *bool     `json:"multiSelect,omitempty"`
	Min           *float64  `json:"min,omitempty"`
	Max           *float64  `json:"max,omitempty"`
}
