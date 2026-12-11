package nds

type UpdateTrafficImageSessionRequest struct {
	TrafficMirrorSessionId   *string `json:"-"`
	ClientToken              *string `json:"-"`
	Action                   *string `json:"-"`
	Name                     *string `json:"name,omitempty"`
	Description              *string `json:"description,omitempty"`
	TrafficMirrorRuleGroupId *string `json:"trafficMirrorRuleGroupId,omitempty"`
	Vni                      *int32  `json:"vni,omitempty"`
	PacketLength             *int32  `json:"packetLength,omitempty"`
}
