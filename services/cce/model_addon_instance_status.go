package cce

type AddonInstanceStatus struct {
	Phase   *string `json:"phase,omitempty"`
	Code    *string `json:"code,omitempty"`
	Message *string `json:"message,omitempty"`
	TraceID *string `json:"traceID,omitempty"`
}
