package cce

type ReconcileResponse struct {
	Code       *string `json:"code,omitempty"`
	Message    *string `json:"message,omitempty"`
	TraceID    *string `json:"traceID,omitempty"`
	Suggestion *int32  `json:"suggestion,omitempty"`
}
