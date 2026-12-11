package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateRuleResponse struct {
	bce.BaseResponse
	TrafficMirrorRuleId *string `json:"trafficMirrorRuleId,omitempty"`
}
