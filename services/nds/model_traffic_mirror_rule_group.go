package nds

type TrafficMirrorRuleGroup struct {
	TrafficMirrorRuleGroupId *string              `json:"trafficMirrorRuleGroupId,omitempty"`
	Name                     *string              `json:"name,omitempty"`
	Description              *string              `json:"description,omitempty"`
	IngressRules             []*TrafficMirrorRule `json:"ingressRules,omitempty"`
	EgressRules              []*TrafficMirrorRule `json:"egressRules,omitempty"`
	BindedMirrorSessionIds   []*string            `json:"bindedMirrorSessionIds,omitempty"`
	CreatedTime              *string              `json:"createdTime,omitempty"`
}
