package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServiceChangelogsResponse struct {
	bce.BaseResponse
	RequestId  *string                `json:"requestId,omitempty"`
	ChangeLogs []*ServiceChangeRecord `json:"changeLogs,omitempty"`
	TotalCount *int32                 `json:"totalCount,omitempty"`
	PageNumber *int32                 `json:"pageNumber,omitempty"`
	PageSize   *int32                 `json:"pageSize,omitempty"`
	OrderBy    *string                `json:"orderBy,omitempty"`
	Order      *string                `json:"order,omitempty"`
}
