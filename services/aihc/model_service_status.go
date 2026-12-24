package aihc

type ServiceStatus struct {
	AccessIPs   *AccessIPConf     `json:"accessIPs,omitempty"`
	AccessPorts []*AccessPortConf `json:"accessPorts,omitempty"`
	BlbShortId  *string           `json:"blbShortId,omitempty"`
	AiGateway   *AIGateWay        `json:"aiGateway,omitempty"`
	BriefStat   *ServiceBriefStat `json:"briefStat,omitempty"`
}
