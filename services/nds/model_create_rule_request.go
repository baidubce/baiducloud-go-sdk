package nds

type CreateRuleRequest struct {
	TrafficMirrorRuleGroupId *string `json:"-"`
	ClientToken              *string `json:"-"`
	Strategy                 *string `json:"strategy,omitempty"`
	Description              *string `json:"description,omitempty"`
	Direction                *string `json:"direction,omitempty"`
	IpVersion                *int32  `json:"ipVersion,omitempty"`
	Priority                 *int32  `json:"priority,omitempty"`
	Protocol                 *string `json:"protocol,omitempty"`
	SrcIp                    *string `json:"srcIp,omitempty"`
	SrcPortRange             *string `json:"srcPortRange,omitempty"`
	DestIp                   *string `json:"destIp,omitempty"`
	DestPortRange            *string `json:"destPortRange,omitempty"`
}
