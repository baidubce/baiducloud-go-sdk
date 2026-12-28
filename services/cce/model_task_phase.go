package cce

type TaskPhase struct {
	PhaseId      *int32  `json:"phaseId,omitempty"`
	PhaseName    *string `json:"phaseName,omitempty"`
	PhaseResult  *string `json:"phaseResult,omitempty"`
	PhaseTime    *string `json:"phaseTime,omitempty"`
	ErrorMessage *string `json:"errorMessage,omitempty"`
}
