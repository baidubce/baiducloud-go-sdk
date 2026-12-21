package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type CheckModelConnectivityResponse struct {
	bce.BaseResponse
	Connectivity *string `json:"connectivity,omitempty"`
}
