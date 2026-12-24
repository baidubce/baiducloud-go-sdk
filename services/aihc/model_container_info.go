package aihc

type ContainerInfo struct {
	ContainerId *string          `json:"containerId,omitempty"`
	Container   *ContainerConf   `json:"container,omitempty"`
	Status      *ContainerStatus `json:"status,omitempty"`
}
