package aihc

type ProbeHandlerConf struct {
	Exec            *ExecAction      `json:"exec,omitempty"`
	HttpGet         *HTTPGetAction   `json:"httpGet,omitempty"`
	TcpSocketAction *TCPSocketAction `json:"tcpSocketAction,omitempty"`
}
