package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryErrorLogsResponse struct {
	bce.BaseResponse
	Result     []*ErrorLogRecord `json:"result,omitempty"`
	Truncated  *bool             `json:"truncated,omitempty"`
	Marker     *string           `json:"marker,omitempty"`
	NextMarker *string           `json:"nextMarker,omitempty"`
}
