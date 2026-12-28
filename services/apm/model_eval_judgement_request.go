package apm

type EvalJudgementRequest struct {
	Prompt   *string         `json:"prompt,omitempty"`
	SkillIds []*string       `json:"skillIds,omitempty"`
	Code     *EvalCode       `json:"code,omitempty"`
	Score    *EvalScoreField `json:"score,omitempty"`
}
