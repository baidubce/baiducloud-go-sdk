package apm

type Evaluator struct {
	Id               *string        `json:"id,omitempty"`
	Name             *string        `json:"name,omitempty"`
	Description      *string        `json:"description,omitempty"`
	CreatedTimestamp *string        `json:"createdTimestamp,omitempty"`
	UpdatedTimestamp *string        `json:"updatedTimestamp,omitempty"`
	Source           *string        `json:"source,omitempty"`
	Tags             []*string      `json:"tags,omitempty"`
	Method           *string        `json:"method,omitempty"`
	Granules         []*string      `json:"granules,omitempty"`
	Judgement        *EvalJudgement `json:"judgement,omitempty"`
}
