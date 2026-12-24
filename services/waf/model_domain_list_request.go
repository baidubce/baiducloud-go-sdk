package waf

type DomainListRequest struct {
	PageNo        *int32  `json:"pageNo,omitempty"`
	PageSize      *int32  `json:"pageSize,omitempty"`
	WafType       *string `json:"wafType,omitempty"`
	InstanceName  *string `json:"instanceName,omitempty"`
	InstanceID    *string `json:"instanceID,omitempty"`
	Subdomain     *string `json:"subdomain,omitempty"`
	DefenseSwitch *int32  `json:"defenseSwitch,omitempty"`
	HcStatus      *int32  `json:"hcStatus,omitempty"`
}
