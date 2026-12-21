package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type SynchronizeMessageSendingResponse struct {
	bce.BaseResponse
	Parts []*Part `json:"parts,omitempty"`
}
