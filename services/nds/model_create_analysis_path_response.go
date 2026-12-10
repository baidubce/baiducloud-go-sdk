package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateAnalysisPathResponse struct {
	bce.BaseResponse
	PathId *string `json:"pathId,omitempty"`
}
