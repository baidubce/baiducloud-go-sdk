package rabbitmq

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTaskListResponse struct {
	bce.BaseResponse
	Marker      *string        `json:"marker,omitempty"`
	IsTruncated *bool          `json:"isTruncated,omitempty"`
	NextMarker  *string        `json:"nextMarker,omitempty"`
	MaxKeys     *int32         `json:"maxKeys,omitempty"`
	Actions     []*interface{} `json:"actions,omitempty"`
}
