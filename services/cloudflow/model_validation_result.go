package cloudflow

type ValidationResult struct {
	FinishedCount *int32 `json:"finishedCount,omitempty"`
	FinishedBytes *int32 `json:"finishedBytes,omitempty"`
	FailedCount   *int32 `json:"failedCount,omitempty"`
}
