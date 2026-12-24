package aihc

type AccessConf struct {
	PublicAccess       *bool              `json:"publicAccess,omitempty"`
	Eip                *string            `json:"eip,omitempty"`
	AiGateway          *AiGatewayConf     `json:"aiGateway,omitempty"`
	NetworkType        *string            `json:"networkType,omitempty"`
	BlbId              *string            `json:"blbId,omitempty"`
	ServiceLabels      *map[string]string `json:"serviceLabels,omitempty"`
	ServiceAnnotations *map[string]string `json:"serviceAnnotations,omitempty"`
}
