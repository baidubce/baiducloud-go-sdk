package apm

type CreateEvaluatorRequest struct {
	Name        *string               `json:"name,omitempty"`
	Description *string               `json:"description,omitempty"`
	Tags        []*string             `json:"tags,omitempty"`
	Method      *string               `json:"method,omitempty"`
	Granules    []*string             `json:"granules,omitempty"`
	Judgement   *EvalJudgementRequest `json:"judgement,omitempty"`
}
