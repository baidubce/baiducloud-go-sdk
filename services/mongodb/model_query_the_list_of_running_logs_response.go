package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryTheListOfRunningLogsResponse struct {
	bce.BaseResponse
	Logs []*LogFile `json:"logs,omitempty"`
}
