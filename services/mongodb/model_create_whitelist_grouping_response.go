package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CreateWhitelistGroupingResponse struct {
	bce.BaseResponse
	Result *bool `json:"result,omitempty"`
}
