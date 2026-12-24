package aihc

type AccessPortConf struct {
	Name          *string `json:"name,omitempty"`
	ContainerPort *int32  `json:"containerPort,omitempty"`
	ServicePort   *int32  `json:"servicePort,omitempty"`
}
