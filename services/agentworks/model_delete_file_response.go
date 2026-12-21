package agentworks

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DeleteFileResponse struct {
	bce.BaseResponse
	Ok *bool `json:"ok,omitempty"`
}
