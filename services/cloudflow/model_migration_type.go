package cloudflow

type MigrationType struct {
	CloudflowType               *string `json:"type,omitempty"`
	IncreaseScanIntervalInHours *int32  `json:"increaseScanIntervalInHours,omitempty"`
	IncreaseTimes               *int32  `json:"increaseTimes,omitempty"`
}
