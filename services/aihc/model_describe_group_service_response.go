package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeGroupServiceResponse struct {
	bce.BaseResponse
	RequestId    *string             `json:"requestId,omitempty"`
	ServiceGroup *ServiceGroupDetail `json:"serviceGroup,omitempty"`
}
