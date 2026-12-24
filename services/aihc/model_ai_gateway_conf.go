package aihc

type AiGatewayConf struct {
	EnableAuth *bool   `json:"enableAuth,omitempty"`
	AigwId     *string `json:"aigwId,omitempty"`
	AigwName   *string `json:"aigwName,omitempty"`
	Strategy   *string `json:"strategy,omitempty"`
	Version    *string `json:"version,omitempty"`
	Protocol   *string `json:"protocol,omitempty"`
}
