package cce

type ClusterSpec struct {
	ClusterID              *string                 `json:"clusterID,omitempty"`
	ClusterName            *string                 `json:"clusterName,omitempty"`
	ClusterType            *string                 `json:"clusterType,omitempty"`
	Description            *string                 `json:"description,omitempty"`
	K8sVersion             *string                 `json:"k8sVersion,omitempty"`
	RuntimeType            *string                 `json:"runtimeType,omitempty"`
	RuntimeVersion         *string                 `json:"runtimeVersion,omitempty"`
	VpcID                  *string                 `json:"vpcID,omitempty"`
	VpcCIDR                *string                 `json:"vpcCIDR,omitempty"`
	VpcCIDRIPv6            *string                 `json:"vpcCIDRIPv6,omitempty"`
	Plugins                []*string               `json:"plugins,omitempty"`
	MasterConfig           *MasterConfig           `json:"masterConfig,omitempty"`
	ContainerNetworkConfig *ContainerNetworkConfig `json:"containerNetworkConfig,omitempty"`
	K8sCustomConfig        *K8SCustomConfig        `json:"k8sCustomConfig,omitempty"`
	PluginsConfig          *string                 `json:"PluginsConfig,omitempty"`
	ForbidDelete           *bool                   `json:"ForbidDelete,omitempty"`
	ResourceChargingOption *map[string]interface{} `json:"ResourceChargingOption,omitempty"`
	AuthenticateMode       *string                 `json:"AuthenticateMode,omitempty"`
	Tags                   []*Tag                  `json:"Tags,omitempty"`
}
