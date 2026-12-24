package aihc

type AlertConf struct {
	NotifyRuleId    *string              `json:"notifyRuleId,omitempty"`
	InsPendingAlert *InsPendingAlertConf `json:"insPendingAlert,omitempty"`
}
