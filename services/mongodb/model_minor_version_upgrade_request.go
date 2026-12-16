package mongodb

type MinorVersionUpgradeRequest struct {
	InstanceId    *string `json:"-"`
	ExecutionMode *string `json:"executionMode,omitempty"`
}
