package nds

type DeleteRuleGroupRequest struct {
	TrafficMirrorRuleGroupId *string `json:"-"`
	ClientToken              *string `json:"-"`
}
