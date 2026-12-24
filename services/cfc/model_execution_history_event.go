package cfc

type ExecutionHistoryEvent struct {
	CostTime    *int64  `json:"costTime,omitempty"`
	EventDetail *string `json:"eventDetail,omitempty"`
	EventId     *string `json:"eventId,omitempty"`
	ExecutionId *string `json:"executionId,omitempty"`
	StateName   *string `json:"stateName,omitempty"`
	Time        *int64  `json:"time,omitempty"`
	CfcType     *string `json:"type,omitempty"`
}
