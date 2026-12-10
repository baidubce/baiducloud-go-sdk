package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type StartAnalysisResponse struct {
	bce.BaseResponse
	ReportId *string `json:"reportId,omitempty"`
}
