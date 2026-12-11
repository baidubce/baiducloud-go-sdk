package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateMirrorSessionResponse struct {
	bce.BaseResponse
	TrafficMirrorSessionId *string `json:"trafficMirrorSessionId,omitempty"`
}
