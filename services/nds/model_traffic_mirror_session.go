package nds

type TrafficMirrorSession struct {
	TrafficMirrorSessionId   *string `json:"trafficMirrorSessionId,omitempty"`
	Name                     *string `json:"name,omitempty"`
	Description              *string `json:"description,omitempty"`
	Status                   *string `json:"status,omitempty"`
	SourceType               *string `json:"sourceType,omitempty"`
	SourceId                 *string `json:"sourceId,omitempty"`
	SourceRootId             *string `json:"sourceRootId,omitempty"`
	DestType                 *string `json:"destType,omitempty"`
	DestId                   *string `json:"destId,omitempty"`
	TrafficMirrorRuleGroupId *string `json:"trafficMirrorRuleGroupId,omitempty"`
	Vni                      *int32  `json:"vni,omitempty"`
	PacketLength             *int32  `json:"packetLength,omitempty"`
	CreatedTime              *string `json:"createdTime,omitempty"`
}
