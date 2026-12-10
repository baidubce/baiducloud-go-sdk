package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetDiagnosisDetailResponse struct {
	bce.BaseResponse
	ResourceInstanceId      *string                  `json:"resourceInstanceId,omitempty"`
	DiagnosisInstanceId     *string                  `json:"diagnosisInstanceId,omitempty"`
	DiagnosisTime           *string                  `json:"diagnosisTime,omitempty"`
	DiagnosisInstanceResult *string                  `json:"diagnosisInstanceResult,omitempty"`
	DiagnosisCategoryItems  []*DiagnosisCategoryItem `json:"diagnosisCategoryItems,omitempty"`
}
