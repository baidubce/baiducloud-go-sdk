package nds

type HistoryDiagnosis struct {
	DiagnosisInstanceId     *string `json:"diagnosisInstanceId,omitempty"`
	DiagnosisInstanceStatus *string `json:"diagnosisInstanceStatus,omitempty"`
	DiagnosisInstanceResult *string `json:"diagnosisInstanceResult,omitempty"`
	DiagnosisTime           *string `json:"diagnosisTime,omitempty"`
}
