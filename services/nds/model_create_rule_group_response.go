package nds

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateRuleGroupResponse struct {
	bce.BaseResponse
	TrafficMirrorRuleGroupId *string `json:"trafficMirrorRuleGroupId,omitempty"`
}
