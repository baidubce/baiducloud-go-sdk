package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryAuditLogRecordsResponse struct {
	bce.BaseResponse
	Logs             []*string `json:"logs,omitempty"`
	LogsOpName       *string   `json:"logs[].opName,omitempty"`
	LogsDbName       *string   `json:"logs[].dbName,omitempty"`
	LogsCollName     *string   `json:"logs[].collName,omitempty"`
	LogsUserName     *string   `json:"logs[].userName,omitempty"`
	LogsOpDetail     *string   `json:"logs[].opDetail,omitempty"`
	LogsRemoteIp     *string   `json:"logs[].remoteIp,omitempty"`
	LogsOpTime       *string   `json:"logs[].opTime,omitempty"`
	ColumnStatistics []*string `json:"columnStatistics,omitempty"`
}
