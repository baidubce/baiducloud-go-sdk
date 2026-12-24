package aihc

type GroupAiGatewayConf struct {
	AigwId     *string `json:"aigwId,omitempty"`
	EnableAuth *bool   `json:"enableAuth,omitempty"`
	Strategy   *string `json:"strategy,omitempty"`
	AigwName   *string `json:"aigwName,omitempty"`
	Version    *string `json:"version,omitempty"`
	Protocol   *string `json:"protocol,omitempty"`
}
