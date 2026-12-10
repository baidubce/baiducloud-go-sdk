package nds

type DiagnosisInstance struct {
	ResourceInstanceId      *string `json:"resourceInstanceId,omitempty"`
	ResourceType            *string `json:"resourceType,omitempty"`
	ResourceRegion          *string `json:"resourceRegion,omitempty"`
	Description             *string `json:"description,omitempty"`
	Count                   *int32  `json:"count,omitempty"`
	DiagnosisInstanceStatus *string `json:"diagnosisInstanceStatus,omitempty"`
	DiagnosisTime           *string `json:"diagnosisTime,omitempty"`
	DiagnosisInstanceResult *string `json:"diagnosisInstanceResult,omitempty"`
	DiagnosisInstanceId     *string `json:"diagnosisInstanceId,omitempty"`
	ResourceDeleted         *bool   `json:"resourceDeleted,omitempty"`
}
