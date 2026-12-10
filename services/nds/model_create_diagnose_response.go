package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateDiagnoseResponse struct {
	bce.BaseResponse
	DiagnosisInstanceId *string `json:"diagnosisInstanceId,omitempty"`
}
