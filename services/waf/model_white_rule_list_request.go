package waf

type WhiteRuleListRequest struct {
	PageNo    *int32    `json:"pageNo,omitempty"`
	PageSize  *int32    `json:"pageSize,omitempty"`
	WafSwitch *int32    `json:"switch,omitempty"`
	Subdomain []*string `json:"subdomain,omitempty"`
	RuleID    *string   `json:"ruleID,omitempty"`
	RuleName  *string   `json:"ruleName,omitempty"`
}
