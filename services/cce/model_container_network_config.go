package cce

type ContainerNetworkConfig struct {
	Mode                 *string `json:"mode,omitempty"`
	IpVersion            *string `json:"ipVersion,omitempty"`
	LbServiceVPCSubnetID *string `json:"lbServiceVPCSubnetID,omitempty"`
	NodePortRangeMin     *int32  `json:"nodePortRangeMin,omitempty"`
	NodePortRangeMax     *int32  `json:"nodePortRangeMax,omitempty"`
	ClusterPodCIDR       *string `json:"clusterPodCIDR,omitempty"`
	ClusterIPServiceCIDR *string `json:"clusterIPServiceCIDR,omitempty"`
	MaxPodsPerNode       *int32  `json:"maxPodsPerNode,omitempty"`
	KubeProxyMode        *string `json:"kubeProxyMode,omitempty"`
}
