package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryASingleSessionResponse struct {
	bce.BaseResponse
	SessionId   *string `json:"sessionId,omitempty"`
	ActorId     *string `json:"actorId,omitempty"`
	Status      *string `json:"status,omitempty"`
	Ended       *bool   `json:"ended,omitempty"`
	EndReason   *string `json:"endReason,omitempty"`
	Title       *string `json:"title,omitempty"`
	ExpireAt    *int64  `json:"expireAt,omitempty"`
	SpecVersion *int64  `json:"specVersion,omitempty"`
	Stale       *bool   `json:"stale,omitempty"`
}
