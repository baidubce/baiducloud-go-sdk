package aihc

type ContainerConf struct {
	Name             *string               `json:"name,omitempty"`
	Cpus             *int32                `json:"cpus,omitempty"`
	Memory           *int32                `json:"memory,omitempty"`
	AcceleratorCount *int32                `json:"acceleratorCount,omitempty"`
	AcceleratorCards *float32              `json:"acceleratorCards,omitempty"`
	Command          []*string             `json:"command,omitempty"`
	RunArgs          []*string             `json:"runArgs,omitempty"`
	Ports            []*PortConf           `json:"ports,omitempty"`
	Envs             *map[string]string    `json:"envs,omitempty"`
	EnvsConf         *map[string]*EnvConf  `json:"envsConf,omitempty"`
	Image            *ImageConf            `json:"image,omitempty"`
	VolumeMounts     []*VolumnMountConf    `json:"volumeMounts,omitempty"`
	ReadinessProbe   *ProbeConf            `json:"readinessProbe,omitempty"`
	StartupsProbe    *ProbeConf            `json:"startupsProbe,omitempty"`
	LivenessProbe    *ProbeConf            `json:"livenessProbe,omitempty"`
	PostStart        *LifecycleHandlerConf `json:"postStart,omitempty"`
	PreStop          *LifecycleHandlerConf `json:"preStop,omitempty"`
	IsInitContainer  *bool                 `json:"isInitContainer,omitempty"`
}
