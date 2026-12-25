package cce

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CheckContainerNetworkCIDRResponse struct {
	bce.BaseResponse
	ClusterIPCIDRConflict *ClusterIPCIDRConflict `json:"clusterIPCIDRConflict,omitempty"`
	ContainerCIDRConflict *ContainerCIDRConflict `json:"containerCIDRConflict,omitempty"`
	ErrMsg                *string                `json:"errMsg,omitempty"`
	IsConflict            *bool                  `json:"isConflict,omitempty"`
	MaxNodeNum            *int32                 `json:"maxNodeNum,omitempty"`
	RequestID             *string                `json:"requestID,omitempty"`
}
