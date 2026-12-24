package cfc

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ListFunctionsResponse struct {
	bce.BaseResponse
	Functions  []*FunctionConfiguration `json:"Functions,omitempty"`
	NextMarker *string                  `json:"NextMarker,omitempty"`
	Total      *int64                   `json:"Total,omitempty"`
}
