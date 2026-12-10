package nds

type DiagnosisCategoryItem struct {
	ResourceInstanceId      *string          `json:"resourceInstanceId,omitempty"`
	DiagnosisInstanceId     *string          `json:"diagnosisInstanceId,omitempty"`
	DiagnosisTime           *string          `json:"diagnosisTime,omitempty"`
	DiagnosisInstanceResult *string          `json:"diagnosisInstanceResult,omitempty"`
	DiagnosisCategoryItems  []*DiagnosisItem `json:"diagnosisCategoryItems,omitempty"`
}
