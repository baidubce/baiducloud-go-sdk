package nds

type UpdateRuleRequest struct {
	TrafficMirrorRuleId *string `json:"-"`
	ClientToken         *string `json:"-"`
	Action              *string `json:"-"`
	Strategy            *string `json:"strategy,omitempty"`
	Description         *string `json:"description,omitempty"`
	Direction           *string `json:"direction,omitempty"`
	Priority            *int32  `json:"priority,omitempty"`
	Protocol            *string `json:"protocol,omitempty"`
	SrcIp               *string `json:"srcIp,omitempty"`
	SrcPortRange        *string `json:"srcPortRange,omitempty"`
	DestIp              *string `json:"destIp,omitempty"`
	DestPortRange       *string `json:"destPortRange,omitempty"`
}
