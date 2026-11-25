package rds

type ModifyConnectionInformationRequest struct {
	SourceAppId    *string       `json:"-"`
	RoGroupId      *string       `json:"-"`
	RoGroupName    *string       `json:"roGroupName,omitempty"`
	Endpoint       *InstanceDict `json:"endpoint,omitempty"`
	LeastAppAmount *int32        `json:"leastAppAmount,omitempty"`
	DelayThreshold *int32        `json:"delayThreshold,omitempty"`
	Port           *int32        `json:"port,omitempty"`
	VnetIp         *string       `json:"vnetIp,omitempty"`
	InetIp         *string       `json:"inetIp,omitempty"`
	Address        *string       `json:"address,omitempty"`
}
