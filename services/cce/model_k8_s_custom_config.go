package cce

type K8SCustomConfig struct {
	KubeAPIQPS   *int32 `json:"kubeAPIQPS,omitempty"`
	KubeAPIBurst *int32 `json:"kubeAPIBurst,omitempty"`
}
