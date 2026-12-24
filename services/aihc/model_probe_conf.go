package aihc

type ProbeConf struct {
	InitialDelaySeconds *int32            `json:"initialDelaySeconds,omitempty"`
	TimeoutSeconds      *int32            `json:"timeoutSeconds,omitempty"`
	PeriodSeconds       *int32            `json:"periodSeconds,omitempty"`
	SuccessThreshold    *int32            `json:"successThreshold,omitempty"`
	FailureThreshold    *int32            `json:"failureThreshold,omitempty"`
	Handler             *ProbeHandlerConf `json:"handler,omitempty"`
}
