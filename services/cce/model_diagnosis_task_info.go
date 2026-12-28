package cce

type DiagnosisTaskInfo struct {
	TaskId        *string      `json:"taskId,omitempty"`
	DiagnosisType *string      `json:"diagnosisType,omitempty"`
	Result        *string      `json:"result,omitempty"`
	StartTime     *string      `json:"startTime,omitempty"`
	EndTime       *string      `json:"endTime,omitempty"`
	Target        *Target      `json:"target,omitempty"`
	TaskPhases    []*TaskPhase `json:"taskPhases,omitempty"`
}
