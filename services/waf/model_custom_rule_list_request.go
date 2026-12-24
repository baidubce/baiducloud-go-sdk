package waf

type CustomRuleListRequest struct {
	PageNo    *int32    `json:"pageNo,omitempty"`
	PageSize  *int32    `json:"pageSize,omitempty"`
	Action    *string   `json:"action,omitempty"`
	WafSwitch *int32    `json:"switch,omitempty"`
	Subdomain []*string `json:"subdomain,omitempty"`
	RuleID    *string   `json:"ruleID,omitempty"`
	RuleName  *string   `json:"ruleName,omitempty"`
}
