package apm

type EvalJudgement struct {
	Prompt     *string             `json:"prompt,omitempty"`
	Parameters []*EvalParameterDef `json:"parameters,omitempty"`
	SkillIds   []*string           `json:"skillIds,omitempty"`
	Skills     []*EvalSkillBrief   `json:"skills,omitempty"`
	Code       *EvalCode           `json:"code,omitempty"`
	Score      *EvalScoreField     `json:"score,omitempty"`
}
