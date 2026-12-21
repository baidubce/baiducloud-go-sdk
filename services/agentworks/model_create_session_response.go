package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateSessionResponse struct {
	bce.BaseResponse
	SessionId *string `json:"sessionId,omitempty"`
	Status    *string `json:"status,omitempty"`
	ExpireAt  *int64  `json:"expireAt,omitempty"`
	Reused    *bool   `json:"reused,omitempty"`
}
