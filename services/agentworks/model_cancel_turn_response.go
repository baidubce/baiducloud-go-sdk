package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CancelTurnResponse struct {
	bce.BaseResponse
	CancelRequested *bool `json:"cancelRequested,omitempty"`
}
