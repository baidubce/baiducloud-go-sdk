package rabbitmq

type Node struct {
	BrokerId   *int32  `json:"brokerId,omitempty"`
	NodeId     *string `json:"nodeId,omitempty"`
	State      *string `json:"state,omitempty"`
	InternalIp *string `json:"internalIp,omitempty"`
	ZoneName   *string `json:"zoneName,omitempty"`
}
