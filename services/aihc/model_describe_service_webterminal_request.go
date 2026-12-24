package aihc

type DescribeServiceWebterminalRequest struct {
	ServiceId              *string `json:"serviceId,omitempty"`
	InstanceId             *string `json:"instanceId,omitempty"`
	ResourcePoolId         *string `json:"resourcePoolId,omitempty"`
	Queue                  *string `json:"queue,omitempty"`
	ResourcePoolType       *string `json:"resourcePoolType,omitempty"`
	CommandType            *string `json:"commandType,omitempty"`
	HandshakeTimeoutSecond *int32  `json:"handshakeTimeoutSecond,omitempty"`
	PingTimeoutSecond      *int32  `json:"pingTimeoutSecond,omitempty"`
}
