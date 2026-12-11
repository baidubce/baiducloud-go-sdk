package nds

type DeleteRuleRequest struct {
	TrafficMirrorRuleId *string `json:"-"`
	ClientToken         *string `json:"-"`
}
