package mongodb


import "github.com/baidubce/baiducloud-go-sdk/bce"



type QueryRegionResponse struct {
	bce.BaseResponse
	 []*string `json:"响应体,omitempty"`
}

