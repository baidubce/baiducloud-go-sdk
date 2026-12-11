package nds

type CreateRuleGroupRequest struct {
	ClientToken *string              `json:"-"`
	Name        *string              `json:"name,omitempty"`
	Description *string              `json:"description,omitempty"`
	Rules       []*TrafficMirrorRule `json:"rules,omitempty"`
}
