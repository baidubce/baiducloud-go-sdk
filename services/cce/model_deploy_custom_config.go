package cce

type DeployCustomConfig struct {
	DockerConfig                   *DockerConfig      `json:"dockerConfig,omitempty"`
	ContainerdConfig               *ContainerdConfig  `json:"containerdConfig,omitempty"`
	KubeletRootDir                 *string            `json:"kubeletRootDir,omitempty"`
	RegistryPullQPS                *int32             `json:"registryPullQPS,omitempty"`
	RegistryBurst                  *int32             `json:"registryBurst,omitempty"`
	PodPidsLimit                   *int32             `json:"podPidsLimit,omitempty"`
	EventRecordQPS                 *int32             `json:"eventRecordQPS,omitempty"`
	EventBurst                     *int32             `json:"eventBurst,omitempty"`
	KubeAPIQPS                     *int32             `json:"kubeAPIQPS,omitempty"`
	KubeAPIBurst                   *int32             `json:"kubeAPIBurst,omitempty"`
	MaxPods                        *int32             `json:"maxPods,omitempty"`
	CpuManagerPolicy               *string            `json:"cpuManagerPolicy,omitempty"`
	TopologyManagerScope           *string            `json:"topologyManagerScope,omitempty"`
	TopologyManagerPolicy          *string            `json:"topologyManagerPolicy,omitempty"`
	CpuCFSQuota                    *bool              `json:"cpuCFSQuota,omitempty"`
	PostUserScriptFailedAutoCordon *bool              `json:"postUserScriptFailedAutoCordon,omitempty"`
	KubeletBindAddressType         *string            `json:"kubeletBindAddressType,omitempty"`
	EnableResourceReserved         *bool              `json:"EnableResourceReserved,omitempty"`
	KubeReserved                   *map[string]string `json:"kubeReserved,omitempty"`
	EnableCordon                   *bool              `json:"enableCordon,omitempty"`
	PreUserScript                  *string            `json:"preUserScript,omitempty"`
	PostUserScript                 *string            `json:"postUserScript,omitempty"`
	KataConfig                     *KataConfig        `json:"kataConfig,omitempty"`
	ResolvConf                     *string            `json:"resolvConf,omitempty"`
	AllowedUnsafeSysctls           *string            `json:"allowedUnsafeSysctls,omitempty"`
	SerializeImagePulls            *bool              `json:"serializeImagePulls,omitempty"`
	EvictionHard                   *map[string]string `json:"evictionHard,omitempty"`
	EvictionSoft                   *map[string]string `json:"evictionSoft,omitempty"`
	EvictionSoftGracePeriod        *map[string]string `json:"evictionSoftGracePeriod,omitempty"`
	ContainerLogMaxFiles           *int32             `json:"containerLogMaxFiles,omitempty"`
	ContainerLogMaxSize            *string            `json:"containerLogMaxSize,omitempty"`
	FeatureGates                   *map[string]bool   `json:"featureGates,omitempty"`
	ReadOnlyPort                   *int32             `json:"readOnlyPort,omitempty"`
	CpuCFSQuotaPeriod              *int32             `json:"cpuCFSQuotaPeriod,omitempty"`
}
