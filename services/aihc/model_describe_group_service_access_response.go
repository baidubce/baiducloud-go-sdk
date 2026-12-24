package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeGroupServiceAccessResponse struct {
	bce.BaseResponse
	RequestId   *string                     `json:"requestId,omitempty"`
	EnableAuth  *bool                       `json:"enableAuth,omitempty"`
	AccessIPs   *AccessIPConf               `json:"accessIPs,omitempty"`
	AccessPorts []*AccessPortConf           `json:"accessPorts,omitempty"`
	AiGateway   *GroupAIGateWay             `json:"aiGateway,omitempty"`
	Domains     *map[string]*DomainInfoList `json:"domains,omitempty"`
}
