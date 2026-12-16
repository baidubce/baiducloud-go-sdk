package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CheckTheWhitelistResponse struct {
	bce.BaseResponse
	SecurityIps []*string `json:"securityIps,omitempty"`
}
