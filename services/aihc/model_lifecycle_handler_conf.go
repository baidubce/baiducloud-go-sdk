package aihc

type LifecycleHandlerConf struct {
	Exec      *ExecAction      `json:"exec,omitempty"`
	HttpGet   *HTTPGetAction   `json:"httpGet,omitempty"`
	TcpSocket *TCPSocketAction `json:"tcpSocket,omitempty"`
	SleepSec  *int32           `json:"sleepSec,omitempty"`
}
