package cloudflow

import "github.com/baidubce/baiducloud-go-sdk/bce"

type GetMigrationResultResponse struct {
	bce.BaseResponse
	Success                  *bool        `json:"success,omitempty"`
	Result                   *interface{} `json:"result,omitempty"`
	ResultFailObjectListURLs []*string    `json:"result.failObjectListURLs,omitempty"`
}
