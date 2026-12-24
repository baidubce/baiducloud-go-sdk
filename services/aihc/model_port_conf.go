package aihc

type PortConf struct {
	Name       *string `json:"name,omitempty"`
	Port       *int32  `json:"port,omitempty"`
	Protocol   *string `json:"protocol,omitempty"`
	Prefix     *string `json:"prefix,omitempty"`
	Rewrite    *string `json:"rewrite,omitempty"`
	AccessPort *int32  `json:"accessPort,omitempty"`
	AccessMode *string `json:"accessMode,omitempty"`
}
