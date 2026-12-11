package nds

type UpdateRuleGroupRequest struct {
	TrafficMirrorRuleGroupId *string `json:"-"`
	ClientToken              *string `json:"-"`
	Action                   *string `json:"-"`
	Name                     *string `json:"name,omitempty"`
	Description              *string `json:"description,omitempty"`
}
