package aihc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeServiceLogsResponse struct {
	bce.BaseResponse
	RequestId  *string   `json:"requestId,omitempty"`
	Logs       []*string `json:"logs,omitempty"`
	NextMarker *string   `json:"nextMarker,omitempty"`
}
