package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServiceResponse struct {
	bce.BaseResponse
	Service   *ServiceConf   `json:"service,omitempty"`
	Status    *ServiceStatus `json:"status,omitempty"`
	Instances []*InsInfo     `json:"instances,omitempty"`
	Creator   *string        `json:"creator,omitempty"`
	CreatedAt *int32         `json:"createdAt,omitempty"`
	UpdatedAt *int32         `json:"updatedAt,omitempty"`
	RequestId *string        `json:"requestId,omitempty"`
}
