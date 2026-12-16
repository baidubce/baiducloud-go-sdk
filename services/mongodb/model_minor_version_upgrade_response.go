package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type MinorVersionUpgradeResponse struct {
	bce.BaseResponse
	CurVersion *string `json:"curVersion,omitempty"`
	TarVersion *string `json:"tarVersion,omitempty"`
}
