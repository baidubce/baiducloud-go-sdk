package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServiceChangelogResponse struct {
	bce.BaseResponse
	ChangeId    *string `json:"changeId,omitempty"`
	Prev        *string `json:"prev,omitempty"`
	ChangeType  *int32  `json:"changeType,omitempty"`
	Description *string `json:"description,omitempty"`
	Creator     *string `json:"creator,omitempty"`
	CreatedAt   *int32  `json:"createdAt,omitempty"`
	Snapshot    *string `json:"snapshot,omitempty"`
	RequestId   *string `json:"requestId,omitempty"`
}
