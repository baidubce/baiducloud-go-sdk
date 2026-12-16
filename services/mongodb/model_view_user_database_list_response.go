package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ViewUserDatabaseListResponse struct {
	bce.BaseResponse
	Marker      *string     `json:"marker,omitempty"`
	MaxKeys     *int32      `json:"maxKeys,omitempty"`
	IsTruncated *bool       `json:"isTruncated,omitempty"`
	NextMarker  *string     `json:"nextMarker,omitempty"`
	Result      []*Database `json:"result,omitempty"`
}
