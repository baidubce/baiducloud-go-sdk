package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServicesResponse struct {
	bce.BaseResponse
	Services   []*ServiceBriefInfo `json:"services,omitempty"`
	TotalCount *int32              `json:"totalCount,omitempty"`
	RequestId  *string             `json:"requestId,omitempty"`
	PageNumber *int32              `json:"pageNumber,omitempty"`
	PageSize   *int32              `json:"pageSize,omitempty"`
	OrderBy    *string             `json:"orderBy,omitempty"`
	Order      *string             `json:"order,omitempty"`
}
