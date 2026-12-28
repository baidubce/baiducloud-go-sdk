package apm

type ApmExportAlarmPoliciesRequest struct {
	PolicyName *string   `json:"policyName,omitempty"`
	PolicyIds  []*string `json:"policyIds,omitempty"`
	State      *string   `json:"state,omitempty"`
	Level      *string   `json:"level,omitempty"`
	MetricKind *string   `json:"metricKind,omitempty"`
	Scope      *string   `json:"scope,omitempty"`
	NotifyId   *string   `json:"notifyId,omitempty"`
	Format     *string   `json:"format,omitempty"`
}
