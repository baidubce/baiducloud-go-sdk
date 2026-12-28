package apm

type Skill struct {
	Id                *string `json:"id,omitempty"`
	Name              *string `json:"name,omitempty"`
	Description       *string `json:"description,omitempty"`
	Source            *string `json:"source,omitempty"`
	CreatedTimestamp  *string `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp  *string `json:"updatedTimestamp,omitempty"`
	RefEvaluatorCount *int32  `json:"refEvaluatorCount,omitempty"`
}
