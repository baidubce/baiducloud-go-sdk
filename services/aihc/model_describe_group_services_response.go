package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeGroupServicesResponse struct {
	bce.BaseResponse
	RequestId     *string              `json:"requestId,omitempty"`
	TotalCount    *int32               `json:"totalCount,omitempty"`
	PageNumber    *int32               `json:"pageNumber,omitempty"`
	PageSize      *int32               `json:"pageSize,omitempty"`
	ServiceGroups []*ServiceGroupBrief `json:"serviceGroups,omitempty"`
}
