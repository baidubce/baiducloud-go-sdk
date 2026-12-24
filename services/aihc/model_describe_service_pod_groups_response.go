package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServicePodGroupsResponse struct {
	bce.BaseResponse
	RequestId        *string           `json:"requestId,omitempty"`
	ResourcePoolId   *string           `json:"resourcePoolId,omitempty"`
	ResourcePoolName *string           `json:"resourcePoolName,omitempty"`
	QueueName        *string           `json:"queueName,omitempty"`
	ServicePodGroups []*InsGroupStatus `json:"servicePodGroups,omitempty"`
}
